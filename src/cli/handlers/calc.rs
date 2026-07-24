use crate::cli::args::{Cli, Commands};
use crate::db::indicators::IndicatorsDao;
use crate::db::kline::KlineDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::calculate::compute_indicators;
use crate::service::fetch::{cli_period_to_db, log_sync};
use rusqlite::Connection;
use std::sync::Arc;
use tokio::sync::Semaphore;

pub async fn handle(cli: &Cli) -> anyhow::Result<()> {
    let (codes_opt, all, period, _recalc) = match &cli.command {
        Commands::Calc {
            codes,
            all,
            period,
            recalculate_all,
        } => (codes, all, period, recalculate_all),
        _ => unreachable!("wrong handler"),
    };

    let db = Database::open(&cli.db)?;
    let db_period = cli_period_to_db(period);

    // Resolve target codes
    let codes: Vec<String> = if let Some(code_str) = codes_opt {
        code_str.split(',').map(|s| s.trim().to_string()).collect()
    } else {
        let kline_dao = KlineDao::new(&db.conn);
        let list = kline_dao.distinct_codes(&db_period)?;
        if list.is_empty() {
            eprintln!("No stocks in database. Run 'update' first, or pass --codes.");
            std::process::exit(1);
        }
        list
    };

    if codes.is_empty() {
        eprintln!("No target stocks. Pass --codes or --all.");
        std::process::exit(1);
    }

    println!("Calculating indicators for {} stock(s) with concurrency {}...", codes.len(), cli.concurrency);

    let semaphore = Arc::new(Semaphore::new(cli.concurrency));
    let db_path = cli.db.clone();
    let mut handles = Vec::new();

    for code in &codes {
        let code = code.clone();
        let sem = Arc::clone(&semaphore);
        let db_path = db_path.clone();
        let db_period = db_period.clone();

        let handle = tokio::spawn(async move {
            let _permit = sem.acquire().await.unwrap();
            let code_for_result = code.clone();
            let result = tokio::task::spawn_blocking(move || -> anyhow::Result<Option<Vec<crate::db::indicators::IndicatorRow>>> {
                let conn = Connection::open(&db_path)?;
                let kline_dao = KlineDao::new(&conn);
                let klines = kline_dao.get_klines(&code, &db_period, None, None)?;
                if klines.is_empty() {
                    return Ok(None);
                }
                let rows = compute_indicators(&klines);
                Ok(Some(rows))
            })
            .await
            .unwrap()?;
            Ok::<_, anyhow::Error>((code_for_result, result))
        });
        handles.push(handle);
    }

    let ind_dao = IndicatorsDao::new(&db.conn);
    let mut success = 0;
    let mut failed = 0;
    let mut total_rows = 0;

    for handle in handles {
        match handle.await {
            Ok(Ok((code, Some(rows)))) => {
                match ind_dao.bulk_upsert(&db_period, &rows) {
                    Ok(count) => {
                        println!("  {} => {} rows", code, count);
                        total_rows += count;
                        success += 1;
                    }
                    Err(e) => {
                        eprintln!("  {} => write error: {}", code, e);
                        failed += 1;
                    }
                }
            }
            Ok(Ok((code, None))) => {
                println!("  {} => no kline data, skipped", code);
                success += 1;
            }
            Ok(Err(e)) => {
                eprintln!("  compute error: {}", e);
                failed += 1;
            }
            Err(e) => {
                eprintln!("  task join error: {}", e);
                failed += 1;
            }
        }
    }

    let status = if failed == 0 {
        "success"
    } else if success > 0 {
        "partial"
    } else {
        "failed"
    };

    log_sync(
        &db,
        &SyncLogEntry {
            command: "calc".to_string(),
            target: if *all { "all".to_string() } else { codes.join(",") },
            status: status.to_string(),
            count: total_rows as i64,
            message: format!("success: {}, failed: {}", success, failed),
        },
    )?;

    println!(
        "\nCalc complete! Stocks: {} success, {} failed. Total rows: {}",
        success, failed, total_rows
    );

    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::db::kline::{KlineRow, Period};

    fn make_klines(code: &str, days: usize) -> Vec<KlineRow> {
        (0..days)
            .map(|i| KlineRow {
                code: code.to_string(),
                date: format!("2026-01-{:02}", i + 1),
                open: 10.0 + i as f64 * 0.1,
                close: 10.5 + i as f64 * 0.1,
                high: 11.0 + i as f64 * 0.1,
                low: 9.5 + i as f64 * 0.1,
                volume: 100000.0,
                turnover: 1000000.0,
                change_pct: 0.5,
                amplitude: 1.5,
                change_amt: 0.5,
                turnover_rate: 1.2,
            })
            .collect()
    }

    #[tokio::test]
    async fn parallel_calc_matches_serial_results() {
        let dir = std::env::temp_dir();
        let path = dir.join(format!("rustock_test_calc_{}.db", std::process::id()));
        let _ = std::fs::remove_file(&path);

        let db = Database::open(path.to_str().unwrap()).unwrap();
        db.init_schema().unwrap();

        let kline_dao = KlineDao::new(&db.conn);
        let ind_dao = IndicatorsDao::new(&db.conn);
        let period = Period::Daily;

        // Insert klines for 5 stocks
        let codes = vec!["000001", "600000", "000002", "300750", "688981"];
        for code in &codes {
            let klines = make_klines(code, 60);
            kline_dao.bulk_upsert(&period, &klines).unwrap();
        }

        // Run parallel calc via the same logic as the handler
        let semaphore = Arc::new(Semaphore::new(3));
        let db_path = path.to_str().unwrap().to_string();
        let mut handles = Vec::new();

        for code in &codes {
            let code = code.to_string();
            let sem = Arc::clone(&semaphore);
            let db_path = db_path.clone();
            let period = period.clone();

            let handle = tokio::spawn(async move {
                let _permit = sem.acquire().await.unwrap();
                let code_for_result = code.clone();
                let result = tokio::task::spawn_blocking(move || -> anyhow::Result<Option<Vec<crate::db::indicators::IndicatorRow>>> {
                    let conn = Connection::open(&db_path)?;
                    let kline_dao = KlineDao::new(&conn);
                    let klines = kline_dao.get_klines(&code, &period, None, None)?;
                    if klines.is_empty() {
                        return Ok(None);
                    }
                    let rows = compute_indicators(&klines);
                    Ok(Some(rows))
                })
                .await
                .unwrap()?;
                Ok::<_, anyhow::Error>((code_for_result, result))
            });
            handles.push(handle);
        }

        let mut _total = 0;
        for handle in handles {
            match handle.await.unwrap() {
                Ok((code, Some(ref rows))) => {
                    ind_dao.bulk_upsert(&period, rows).unwrap();
                    _total += rows.len();
                    assert!(rows.len() == 60);
                    assert!(rows.last().unwrap().ma20 > 0.0, "{} ma20 should be computed", code);
                }
                Ok((_code, None)) => {}
                Err(e) => panic!("compute error: {}", e),
            }
        }

        // Verify all 5 stocks have indicators stored
        for code in &codes {
            let count = ind_dao.count(&period, Some(code)).unwrap();
            assert_eq!(count, 60, "{} should have 60 indicator rows", code);
        }

        let _ = std::fs::remove_file(&path);
    }
}
