use crate::crawler::fetcher::{self, AdjustType, KlinePeriod};
use crate::crawler::model::Kline as CrawlerKline;
use crate::db::kline::{KlineDao, KlineRow, Period};
use crate::db::stocks::{StockRow, StocksDao};
use crate::db::sync_log::SyncLogDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use chrono::NaiveDate;
use reqwest::Client;

/// Convert a crawler Kline to a DB KlineRow
pub fn crawler_kline_to_row(kline: &CrawlerKline, code: &str) -> KlineRow {
    KlineRow {
        code: code.to_string(),
        date: normalize_date(&kline.date),
        open: kline.open,
        close: kline.close,
        high: kline.high,
        low: kline.low,
        volume: kline.volume,
        turnover: kline.turnover,
        change_pct: kline.change_pct,
        amplitude: kline.amplitude,
        change_amt: kline.change_amt,
        turnover_rate: kline.turnover_rate,
    }
}

/// Convert "2026-01-05" format (already standard) — just pass through.
/// The crawler returns dates like "2026-01-05" already.
fn normalize_date(date: &str) -> String {
    date.to_string()
}

/// Calculate the next day after a given date string (YYYY-MM-DD format)
pub fn next_day(date: &str) -> Option<String> {
    let parsed = NaiveDate::parse_from_str(date, "%Y-%m-%d").ok()?;
    let next = parsed.succ_opt()?;
    Some(next.format("%Y-%m-%d").to_string())
}

/// Convert YYYYMMDD to YYYY-MM-DD
pub fn yyyymmdd_to_iso(date: &str) -> String {
    if date.len() == 8 {
        format!("{}-{}-{}", &date[0..4], &date[4..6], &date[6..8])
    } else {
        date.to_string()
    }
}

/// Convert YYYY-MM-DD to YYYYMMDD
pub fn iso_to_yyyymmdd(date: &str) -> String {
    date.replace('-', "")
}

/// Get today's date as YYYYMMDD
pub fn today_yyyymmdd() -> String {
    chrono::Local::now().format("%Y%m%d").to_string()
}

/// Default start date for stocks with no existing data (~3 years ago, YYYY-MM-DD).
pub fn default_start_date() -> String {
    chrono::Local::now()
        .checked_sub_signed(chrono::Duration::days(1095))
        .map(|d| d.format("%Y-%m-%d").to_string())
        .unwrap_or_else(|| "2020-01-01".to_string())
}

/// Map CLI Period to crawler KlinePeriod
pub fn period_to_crawler(period: &Period) -> KlinePeriod {
    match period {
        Period::Daily => KlinePeriod::Daily,
        Period::Weekly => KlinePeriod::Weekly,
        Period::Monthly => KlinePeriod::Monthly,
    }
}

/// Map CLI AdjustType to crawler AdjustType
pub fn adjust_to_crawler(adjust: &crate::cli::args::AdjustType) -> fetcher::AdjustType {
    match adjust {
        crate::cli::args::AdjustType::None => AdjustType::None,
        crate::cli::args::AdjustType::Qfq => AdjustType::Qfq,
        crate::cli::args::AdjustType::Hfq => AdjustType::Hfq,
    }
}

/// Get the DB Period from CLI Period
pub fn cli_period_to_db(period: &crate::cli::args::Period) -> Period {
    match period {
        crate::cli::args::Period::Daily => Period::Daily,
        crate::cli::args::Period::Weekly => Period::Weekly,
        crate::cli::args::Period::Monthly => Period::Monthly,
    }
}

/// Fetch and store kline data for a single stock (incremental)
pub async fn fetch_and_store_klines(
    db: &Database,
    client: &Client,
    code: &str,
    period: &Period,
    adjust: &crate::cli::args::AdjustType,
    from_override: Option<&str>,
) -> anyhow::Result<usize> {
    let kline_dao = KlineDao::new(&db.conn);
    let crawler_period = period_to_crawler(period);
    let crawler_adjust = adjust_to_crawler(adjust);

    // Determine start date
    let start_date = if let Some(from) = from_override {
        from.to_string()
    } else {
        match kline_dao.get_latest_date(code, period)? {
            Some(latest) => {
                // Start from the day after the latest
                next_day(&latest).unwrap_or_else(default_start_date)
            }
            None => default_start_date(),
        }
    };

    let end_date = today_yyyymmdd();
    let start_yyyymmdd = iso_to_yyyymmdd(&start_date);

    // Fetch from crawler
    let klines = fetcher::fetch_a_stock_kline_history(
        client,
        code,
        crawler_period,
        &start_yyyymmdd,
        &end_date,
        crawler_adjust,
    )
    .await?;

    if klines.is_empty() {
        return Ok(0);
    }

    // Convert to DB rows
    let rows: Vec<KlineRow> = klines
        .iter()
        .map(|k| crawler_kline_to_row(k, code))
        .collect();

    // Bulk upsert
    let count = kline_dao.bulk_upsert(period, &rows)?;
    Ok(count)
}

/// Fetch kline data for multiple stocks concurrently, then write to DB sequentially.
/// Returns (success_count, failed_count).
pub async fn fetch_and_store_batch(
    db: &Database,
    client: &Client,
    codes: &[String],
    period: &Period,
    adjust: &crate::cli::args::AdjustType,
    from_override: Option<&str>,
    concurrency: usize,
) -> anyhow::Result<(usize, usize)> {
    use tokio::sync::Semaphore;
    use std::sync::Arc;

    let semaphore = Arc::new(Semaphore::new(concurrency));
    let mut handles = Vec::new();
    let mut success = 0;
    let mut failed = 0;

    for code in codes {
        let code = code.clone();
        let client = client.clone();
        let period = period_to_crawler(period);
        let adjust = adjust_to_crawler(adjust);
        let start_date = if let Some(from) = from_override {
            from.to_string()
        } else {
            let kline_dao = KlineDao::new(&db.conn);
            match kline_dao.get_latest_date(&code, &cli_period_to_db(match period {
                KlinePeriod::Daily => &crate::cli::args::Period::Daily,
                KlinePeriod::Weekly => &crate::cli::args::Period::Weekly,
                KlinePeriod::Monthly => &crate::cli::args::Period::Monthly,
            }))? {
                Some(latest) => next_day(&latest).unwrap_or_else(default_start_date),
                None => default_start_date(),
            }
        };
        let end_date = today_yyyymmdd();
        let start_yyyymmdd = iso_to_yyyymmdd(&start_date);
        // Already up to date: requested start is in the future, nothing to fetch.
        if start_yyyymmdd > end_date {
            success += 1;
            continue;
        }
        let sem = Arc::clone(&semaphore);

        let handle = tokio::spawn(async move {
            let _permit = sem.acquire().await.unwrap();
            let result = fetcher::fetch_a_stock_kline_history(
                &client,
                &code,
                period,
                &start_yyyymmdd,
                &end_date,
                adjust,
            )
            .await;
            (code, result)
        });
        handles.push(handle);
    }

    let kline_dao = KlineDao::new(&db.conn);

    for handle in handles {
        match handle.await {
            Ok((code, Ok(klines))) => {
                if klines.is_empty() {
                    println!("  {} => up to date", code);
                    success += 1;
                    continue;
                }
                let rows: Vec<KlineRow> = klines
                    .iter()
                    .map(|k| crawler_kline_to_row(k, &code))
                    .collect();
                let count = kline_dao.bulk_upsert(
                    &cli_period_to_db(match period_to_crawler(period) {
                        KlinePeriod::Daily => &crate::cli::args::Period::Daily,
                        KlinePeriod::Weekly => &crate::cli::args::Period::Weekly,
                        KlinePeriod::Monthly => &crate::cli::args::Period::Monthly,
                    }),
                    &rows,
                )?;
                println!("  {} => {} rows", code, count);
                success += 1;
            }
            Ok((code, Err(e))) => {
                eprintln!("  {} => error: {}", code, e);
                failed += 1;
            }
            Err(e) => {
                eprintln!("  task join error: {}", e);
                failed += 1;
            }
        }
    }

    Ok((success, failed))
}

/// Log a sync operation
pub fn log_sync(db: &Database, entry: &SyncLogEntry) -> anyhow::Result<()> {
    let dao = SyncLogDao::new(&db.conn);
    dao.insert(entry)
}

/// Fetch the full A-share market stock list, upsert into stocks table,
/// and return all stock codes.
pub async fn sync_stock_list(db: &Database, client: &Client) -> anyhow::Result<Vec<String>> {
    let stocks = fetcher::fetch_all_market_quotes(client).await?;

    let now = chrono::Local::now().format("%Y%m%d").to_string();

    let rows: Vec<StockRow> = stocks
        .iter()
        .filter(|s| is_tradable_a_share(&s.code))
        .map(|s| {
            let market = if s.code.starts_with('6') { 1 } else { 0 };
            let list_date = f64_to_date_string(s.listing_date);
            StockRow {
                code: s.code.clone(),
                name: s.name.clone(),
                market,
                list_date,
                last_quote: Some(now.clone()),
            }
        })
        .collect();

    if rows.is_empty() {
        eprintln!("Warning: No tradable stocks from market API (network issue?). Using existing DB stocks.");
        let dao = StocksDao::new(&db.conn);
        return dao.list_all_codes();
    }

    let dao = StocksDao::new(&db.conn);
    dao.bulk_upsert(&rows)?;

    let codes = dao.list_all_codes()?;
    println!(
        "Fetched {} stocks from market, {} total in database",
        rows.len(),
        codes.len()
    );

    Ok(codes)
}

fn f64_to_date_string(val: Option<f64>) -> Option<String> {
    val.map(|v| {
        let int_val = v as i64;
        format!(
            "{:04}-{:02}-{:02}",
            int_val / 10000,
            (int_val % 10000) / 100,
            int_val % 100
        )
    })
}

/// Filter stock codes to only include tradable A-shares that ordinary investors can buy.
/// Includes: 沪市主板(600/601/603/605), 深市主板含中小板(000/001/002),
/// 创业板(300/301), 科创板(688), 北交所(830-874).
/// Excludes: B股(900/200), 老三板(400/420), 板块指数(BK), 及其他非个股代码.
fn is_tradable_a_share(code: &str) -> bool {
    if code.len() != 6 {
        return false;
    }
    let first = &code[..1];
    let prefix = &code[..3];
    // Non-numeric first char (e.g. BKxxxx)
    if !first.chars().all(|c| c.is_ascii_digit()) {
        return false;
    }
    match prefix {
        // 沪市主板
        "600" | "601" | "603" | "605" => true,
        // 深市主板（含中小板）
        "000" | "001" | "002" => true,
        // 创业板
        "300" | "301" => true,
        // 科创板
        "688" => true,
        // 北交所
        "830" | "831" | "832" | "833" | "834" | "835"
        | "836" | "837" | "838" | "839"
        | "870" | "871" | "872" | "873" | "874" => true,
        _ => false,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn convert_crawler_kline_to_row() {
        let crawler_kline = CrawlerKline {
            date: "2026-01-05".to_string(),
            open: 10.0,
            close: 10.5,
            high: 11.0,
            low: 9.5,
            volume: 100000.0,
            turnover: 1000000.0,
            amplitude: 1.5,
            change_pct: 5.0,
            change_amt: 0.5,
            turnover_rate: 1.2,
        };

        let row = crawler_kline_to_row(&crawler_kline, "000001");

        assert_eq!(row.code, "000001");
        assert_eq!(row.date, "2026-01-05");
        assert!((row.open - 10.0).abs() < f64::EPSILON);
        assert!((row.close - 10.5).abs() < f64::EPSILON);
        assert!((row.high - 11.0).abs() < f64::EPSILON);
        assert!((row.low - 9.5).abs() < f64::EPSILON);
        assert!((row.volume - 100000.0).abs() < f64::EPSILON);
        assert!((row.turnover - 1000000.0).abs() < f64::EPSILON);
        assert!((row.change_pct - 5.0).abs() < f64::EPSILON);
        assert!((row.amplitude - 1.5).abs() < f64::EPSILON);
        assert!((row.change_amt - 0.5).abs() < f64::EPSILON);
        assert!((row.turnover_rate - 1.2).abs() < f64::EPSILON);
    }

    #[test]
    fn next_day_basic() {
        assert_eq!(next_day("2026-01-05"), Some("2026-01-06".to_string()));
    }

    #[test]
    fn next_day_month_boundary() {
        assert_eq!(next_day("2026-01-31"), Some("2026-02-01".to_string()));
    }

    #[test]
    fn next_day_year_boundary() {
        assert_eq!(next_day("2026-12-31"), Some("2027-01-01".to_string()));
    }

    #[test]
    fn next_day_leap_year() {
        assert_eq!(next_day("2024-02-28"), Some("2024-02-29".to_string()));
        assert_eq!(next_day("2024-02-29"), Some("2024-03-01".to_string()));
    }

    #[test]
    fn next_day_non_leap_year() {
        assert_eq!(next_day("2025-02-28"), Some("2025-03-01".to_string()));
    }

    #[test]
    fn next_day_invalid_returns_none() {
        assert_eq!(next_day("invalid"), None);
    }

    #[test]
    fn yyyymmdd_to_iso_conversion() {
        assert_eq!(yyyymmdd_to_iso("20260105"), "2026-01-05");
        assert_eq!(yyyymmdd_to_iso("20261231"), "2026-12-31");
    }

    #[test]
    fn iso_to_yyyymmdd_conversion() {
        assert_eq!(iso_to_yyyymmdd("2026-01-05"), "20260105");
        assert_eq!(iso_to_yyyymmdd("2026-12-31"), "20261231");
    }

    #[test]
    fn period_mapping() {
        assert!(matches!(
            period_to_crawler(&Period::Daily),
            KlinePeriod::Daily
        ));
        assert!(matches!(
            period_to_crawler(&Period::Weekly),
            KlinePeriod::Weekly
        ));
        assert!(matches!(
            period_to_crawler(&Period::Monthly),
            KlinePeriod::Monthly
        ));
    }

    #[test]
    fn is_tradable_sh_main_board() {
        assert!(is_tradable_a_share("600000"));
        assert!(is_tradable_a_share("601857"));
        assert!(is_tradable_a_share("603259"));
        assert!(is_tradable_a_share("605117"));
    }

    #[test]
    fn is_tradable_sz_main_board() {
        assert!(is_tradable_a_share("000001"));
        assert!(is_tradable_a_share("001234"));
        assert!(is_tradable_a_share("002475"));
    }

    #[test]
    fn is_tradable_growth_and_star() {
        assert!(is_tradable_a_share("300750"));
        assert!(is_tradable_a_share("301234"));
        assert!(is_tradable_a_share("688981"));
    }

    #[test]
    fn is_tradable_bse() {
        assert!(is_tradable_a_share("830123"));
        assert!(is_tradable_a_share("839456"));
        assert!(is_tradable_a_share("874123"));
    }

    #[test]
    fn is_not_tradable_b_share() {
        assert!(!is_tradable_a_share("900901"));
        assert!(!is_tradable_a_share("200002"));
    }

    #[test]
    fn is_not_tradable_three_board() {
        assert!(!is_tradable_a_share("400001"));
        assert!(!is_tradable_a_share("420016"));
    }

    #[test]
    fn is_not_tradable_bk_index() {
        assert!(!is_tradable_a_share("BK0477"));
    }

    #[test]
    fn is_not_tradable_short_code() {
        assert!(!is_tradable_a_share("00001"));
        assert!(!is_tradable_a_share("60000"));
    }

    #[test]
    fn is_not_tradable_other_prefix() {
        assert!(!is_tradable_a_share("700001"));
        assert!(!is_tradable_a_share("123456"));
    }

    #[test]
    fn default_start_date_is_recent() {
        let start = default_start_date();
        assert!(
            start.as_str() >= "2020-01-01",
            "default start '{}' should not be before 2020",
            start
        );
        let today = today_yyyymmdd();
        assert!(
            start.replace('-', "").as_str() < today.as_str(),
            "default start '{}' should be before today '{}'",
            start,
            today
        );
        let start_year: i32 = start[..4].parse().unwrap();
        let this_year: i32 = today[..4].parse().unwrap();
        assert!(
            this_year - start_year <= 4,
            "start year {} too far from current year {}",
            start_year,
            this_year
        );
    }

}
