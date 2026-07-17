use crate::crawler::fetcher::{AdjustType, KlinePeriod};

mod crawler;
mod indicators;
mod model;

#[tokio::main]
async fn main() {
    let client = crawler::fetcher::build_client();
    match crawler::fetcher::fetch_a_stock_kline_history(
        &client,
        "920992",          // 平安银行股票代码
        KlinePeriod::Daily,    // 日线级别
        "20260101",        // 从24年年初开始
        "20260622",        // 到24年中
        AdjustType::Qfq, // 前复权
    )
    .await
    {
        Ok(data) => {
            println!("获取数据成功: {:?}", data);
        }
        Err(e) => println!("获取数据失败: {}", e),
    }
}
