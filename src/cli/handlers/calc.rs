use crate::cli::args::{Cli, Commands};
use crate::db::indicators::IndicatorsDao;
use crate::db::kline::KlineDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::calculate::compute_indicators;
use crate::service::fetch::{cli_period_to_db, log_sync};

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

    // Resolve target codes. `--all` / default operate on every stock that
    // already has kline data in the database (the `stocks` table is only
    // populated by a full market scan, which this tool does not perform).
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

    println!("Calculating indicators for {} stock(s)...", codes.len());

    let kline_dao = KlineDao::new(&db.conn);
    let ind_dao = IndicatorsDao::new(&db.conn);
    let mut success = 0;
    let mut failed = 0;
    let mut total_rows = 0;

    for code in &codes {
        let klines = kline_dao.get_klines(code, &db_period, None, None)?;
        if klines.is_empty() {
            println!("  {} => no kline data, skipped", code);
            continue;
        }
        let rows = compute_indicators(&klines);
        match ind_dao.bulk_upsert(&db_period, &rows) {
            Ok(count) => {
                println!("  {} => {} rows", code, count);
                total_rows += count;
                success += 1;
            }
            Err(e) => {
                eprintln!("  {} => error: {}", code, e);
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
