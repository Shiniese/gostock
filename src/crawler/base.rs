use rand::Rng;
use reqwest::{Client, RequestBuilder, StatusCode};
use std::{cmp::min, time::Duration};
use thiserror::Error;

// 常量配置（和Go版本一致）
const DEFAULT_MAX_RETRIES: u32 = 10;
const DEFAULT_INITIAL_WAIT: Duration = Duration::from_secs(1);
const DEFAULT_MAX_WAIT: Duration = Duration::from_secs(60);

// 自定义错误类型
#[derive(Error, Debug)]
pub enum RequestError {
    #[error("HTTP error {0}: {1}")]
    HttpError(u16, String),
    #[error("Request failed: {0}")]
    ReqwestError(#[from] reqwest::Error),
    #[error("JSON parse failed: {0}")]
    JsonError(#[from] serde_json::Error),
    #[error("Context cancelled")]
    Cancelled,
}

// 设置公共请求头
fn set_headers(req: RequestBuilder) -> RequestBuilder {
    req
        .header("Accept", "*/*")
        .header("Accept-Language", "zh-CN,zh;q=0.9,ko;q=0.8,ja;q=0.7,en;q=0.6")
        .header("Connection", "keep-alive")
        .header("Referer", "https://quote.eastmoney.com/center/gridlist.html")
        .header("Sec-Fetch-Dest", "script")
        .header("Sec-Fetch-Mode", "no-cors")
        .header("Sec-Fetch-Site", "same-site")
        .header("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36")
        .header("sec-ch-ua", r#""Chromium";v="146", "Not-A.Brand";v="24", "Google Chrome";v="146""#)
        .header("sec-ch-ua-mobile", "?0")
        .header("sec-ch-ua-platform", r#""Linux""#)

        .header("Cookie", "qgqp_b_id=0de8b28afaaf4a01f21ca7a977a26af1; st_nvi=xWzU6lZzYN6coXyBQBllx2214; nid18=058585a5f22c0777e008d8d7462b09a8; nid18_create_time=1782024685563; gviem=ts_8p7jnDO-khYfcgBRLYfa43; gviem_create_time=1782024685563; wsc_checkuser_ok=1")
}

// 发送请求带指数退避重试
pub async fn request_data(
    client: &Client,
    method: reqwest::Method,
    url: &str,
    query: &str,
    body: Option<Vec<u8>>,
) -> Result<Vec<u8>, RequestError> {
    let mut last_err = None;

    for attempt in 0..=DEFAULT_MAX_RETRIES {
        // 构造请求URL（包含查询参数）
        let full_url = if query.is_empty() {
            url.to_string()
        } else {
            format!("{}?{}", url, query)
        };

        // 构造请求
        let mut req = client.request(method.clone(), full_url);
        if let Some(ref body) = body {
            req = req.body(body.clone());
        }
        req = set_headers(req);

        match req.send().await {
            Ok(resp) => {
                let status = resp.status();
                if status.is_success()
                    && status != StatusCode::TOO_MANY_REQUESTS
                    && status.as_u16() < 500
                {
                    // 成功直接返回数据
                    let bytes = resp.bytes().await?;
                    return Ok(bytes.to_vec());
                }
                // 可重试错误
                last_err = Some(RequestError::HttpError(status.as_u16(), status.to_string()));
            }
            Err(e) => {
                // 判断是否是可重试的网络错误
                if e.is_timeout() || e.is_connect() || e.is_request() {
                    last_err = Some(RequestError::ReqwestError(e));
                } else {
                    // 不可重试错误直接返回
                    return Err(RequestError::ReqwestError(e));
                }
            }
        }

        // 最后一次重试不需要等待
        if attempt == DEFAULT_MAX_RETRIES {
            break;
        }

        // 指数退避等待
        let base_wait = min(DEFAULT_INITIAL_WAIT * 2u32.pow(attempt), DEFAULT_MAX_WAIT);
        let wait_time =
            Duration::from_millis(rand::thread_rng().gen_range(0..base_wait.as_millis() as u64));
        tokio::time::sleep(wait_time).await;
    }

    Err(last_err.unwrap_or(RequestError::Cancelled))
}
