use crate::cli::args::Cli;
use crate::crawler::fetcher::build_client;
use crate::db::kline::KlineDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::fetch::{fetch_and_store_batch, log_sync, cli_period_to_db};

pub async fn handle(cli: &Cli) -> anyhow::Result<()> {
    let args = match &cli.command {
        crate::cli::args::Commands::Update {
            codes,
            all,
            period,
            from,
            adjust,
        } => (codes, all, period, from, adjust),
        _ => unreachable!("wrong handler"),
    };

    let (codes_opt, all, period, from_opt, adjust) = args;
    let db_period = cli_period_to_db(period);

    // Parse codes
    let mut codes = Vec::new();
    if let Some(code_str) = codes_opt {
        codes = code_str.split(',').map(|s| s.trim().to_string()).collect();
    }

    // If --all is passed, operate on every stock that already has kline data
    if *all {
        let db = Database::open(&cli.db)?;
        let kline_dao = KlineDao::new(&db.conn);
        codes = kline_dao.distinct_codes(&db_period)?;
        if codes.is_empty() {
            eprintln!("No stocks found in database. Run 'update --codes <list>' first, or pass --codes.");
            return Ok(());
        }
    }

    if codes.is_empty() && !*all {
        eprintln!("Either --codes or --all must be specified.");
        std::process::exit(1);
    }

    println!(
        "Updating {} stock(s) {}...",
        codes.len(),
        if *all { "(all in DB)" } else { "" }
    );

    let db = Database::open(&cli.db)?;
    let client = build_client();
    let from_str = from_opt.as_deref();

    let (success, failed) = fetch_and_store_batch(
        &db,
        &client,
        &codes,
        &db_period,
        adjust,
        from_str,
        cli.concurrency,
    )
    .await?;

    // Log the result
    let target = if *all {
        "all".to_string()
    } else {
        codes.join(",")
    };
    let status = if failed == 0 {
        "success"
    } else if success > 0 {
        "partial"
    } else {
        "failed"
    };

    let message = format!("success: {}, failed: {}", success, failed);
    log_sync(
        &db,
        &SyncLogEntry {
            command: "update".to_string(),
            target,
            status: status.to_string(),
            count: success as i64,
            message,
        },
    )?;

    println!("\nUpdate complete! Success: {}, Failed: {}", success, failed);

    Ok(())
}
