use crate::crawler::fetcher::{self, AdjustType, KlinePeriod};
use crate::crawler::model::Kline as CrawlerKline;
use crate::db::kline::{KlineRow, KlineDao, Period};
use crate::db::sync_log::SyncLogDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use chrono::NaiveDate;
use reqwest::Client;
use std::sync::Arc;
use tokio::sync::Semaphore;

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
                next_day(&latest).unwrap_or_else(|| "19900101".to_string())
            }
            None => "19900101".to_string(),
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
                Some(latest) => next_day(&latest).unwrap_or_else(|| "19900101".to_string()),
                None => "19900101".to_string(),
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
}
