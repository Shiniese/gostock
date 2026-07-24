use super::base::{RequestError, request_data};
use super::model::{DataJson, Kline, Stock, StockZhAHist};

use reqwest::Client;
use std::sync::Arc;
use std::time::Duration;
use tokio::sync::Semaphore;

const CLIENT_TIMEOUT: Duration = Duration::from_secs(5);
const PAGE_SIZE: i32 = 200;
const MAX_CONCURRENCY: usize = 10;

// 全局HTTP客户端（复用连接池）
pub fn build_client() -> Client {
    Client::builder()
        .timeout(CLIENT_TIMEOUT)
        .pool_max_idle_per_host(32)
        .http2_keep_alive_timeout(Duration::from_secs(30))
        .build()
        .expect("HTTP client build failed")
}

// 从行情接口分页拉取单页标的行情数据
async fn fetch_market_quote_page(
    client: &Client,
    page_size: i32,
    page_current: i32,
) -> Result<DataJson, RequestError> {
    // 构造查询参数
    let ts = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_millis();
    let query = format!(
        "pn={page_current}&pz={page_size}&po=1&np=1&ut=bd1d9ddb04089700cf9c27f6f7426281&fltt=2&invt=2&fid=f12&fs=m:0 t:6,m:0 t:80,m:1 t:2,m:1 t:23,m:0 t:81 s:2048&fields=f2,f3,f4,f5,f6,f7,f8,f9,f10,f11,f12,f14,f15,f16,f17,f18,f20,f21,f22,f23,f24,f25,f26,f37,f38,f39,f40,f41,f45,f46,f48,f49,f57,f61,f100,f112,f113,f114,f115,f221&_={ts}"
    );

    let body = request_data(
        client,
        reqwest::Method::GET,
        "http://82.push2.eastmoney.com/api/qt/clist/get",
        &query,
        None,
    )
    .await?;

    let data: DataJson = serde_json::from_slice(&body)?;
    Ok(data)
}

// 并发拉取全市场标的完整行情数据
pub async fn fetch_all_market_quotes(client: &Client) -> Result<Vec<Stock>, RequestError> {
    let first_page = match fetch_market_quote_page(client, PAGE_SIZE, 1).await {
        Ok(page) => {
            println!("拉取第 1 页成功");
            page
        }
        Err(e) => {
            eprintln!("拉取第 1 页失败: {:?}", e);
            return Ok(Vec::new());
        }
    };

    let total = first_page.data.total;
    if total <= 0 {
        return Ok(Vec::new());
    }

    let mut stocks = Vec::with_capacity(total as usize);
    stocks.extend(first_page.data.diff);

    let page_count = (total + PAGE_SIZE - 1) / PAGE_SIZE;
    println!("总页数: {}", page_count);
    if page_count <= 1 {
        return Ok(stocks);
    }

    let semaphore = Arc::new(Semaphore::new(MAX_CONCURRENCY));
    let mut handles: Vec<tokio::task::JoinHandle<Result<Option<Vec<Stock>>, RequestError>>> =
        Vec::new();

    for page in 2..=page_count {
        let client_clone = client.clone();
        let semaphore_clone = Arc::clone(&semaphore);

        let handle = tokio::spawn(async move {
            let _permit = semaphore_clone
                .acquire()
                .await
                .map_err(|_e| RequestError::Cancelled)?;

            match fetch_market_quote_page(&client_clone, PAGE_SIZE, page).await {
                Ok(page_data) => {
                    println!("拉取成功 page={}", page);
                    Ok(Some(page_data.data.diff))
                }
                Err(e) => {
                    println!("拉取失败 page={} error={:?}", page, e);
                    Ok(None)
                }
            }
        });

        handles.push(handle);
    }

    for handle in handles {
        if let Ok(Ok(Some(page_stocks))) = handle.await {
            stocks.extend(page_stocks);
        }
    }

    Ok(stocks)
}

pub enum KlinePeriod {
    Daily,
    Weekly,
    Monthly,
}

impl KlinePeriod {
    fn to_code(&self) -> &str {
        match self {
            KlinePeriod::Daily => "101",
            KlinePeriod::Weekly => "102",
            KlinePeriod::Monthly => "103",
        }
    }
}

pub enum AdjustType {
    None,
    Qfq,
    Hfq,
}

impl AdjustType {
    fn to_code(&self) -> &str {
        match self {
            AdjustType::None => "0",
            AdjustType::Qfq => "1",
            AdjustType::Hfq => "2",
        }
    }
}

// 获取中国A股股票的历史K线数据，支持日/周/月K线周期以及前复权/后复权/不复权的价格调整方式
pub async fn fetch_a_stock_kline_history(
    client: &Client,
    symbol: &str,
    period: KlinePeriod,
    start_date: &str,
    end_date: &str,
    adjust: AdjustType,
) -> Result<Vec<Kline>, RequestError> {
    let secid = if symbol.starts_with('6') {
        format!("1.{}", symbol)
    } else {
        format!("0.{}", symbol)
    };

    let ts = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_millis();

    let query = format!(
        "fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f116&ut=7eea3edcaed734bea9cbfc24409ed989&klt={}&fqt={}&secid={}&beg={}&end={}&_={}",
        period.to_code(),
        adjust.to_code(),
        secid,
        start_date,
        end_date,
        ts
    );

    let body = request_data(
        client,
        reqwest::Method::GET,
        "http://push2his.eastmoney.com/api/qt/stock/kline/get",
        &query,
        None,
    )
    .await?;

    let hist_data: StockZhAHist = serde_json::from_slice(&body)?;

    Ok(hist_data.data.klines)
}
