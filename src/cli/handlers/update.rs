use crate::cli::args::Cli;
use crate::crawler::fetcher::build_client;
use crate::db::kline::KlineDao;
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::fetch::{cli_period_to_db, fetch_and_store_batch, log_sync, sync_stock_list};

pub async fn handle(cli: &Cli) -> anyhow::Result<()> {
    let args = match &cli.command {
        crate::cli::args::Commands::Update {
            codes,
            all,
            market,
            period,
            from,
            adjust,
        } => (codes, all, market, period, from, adjust),
        _ => unreachable!("wrong handler"),
    };

    let (codes_opt, all, market, period, from_opt, adjust) = args;
    let db_period = cli_period_to_db(period);

    // Validate mutual exclusion: --codes, --all, --market are mutually exclusive
    let flags: u8 = [codes_opt.is_some(), *all, *market]
        .iter()
        .map(|&b| b as u8)
        .sum();
    if flags > 1 {
        eprintln!("Error: --codes, --all, and --market are mutually exclusive.");
        std::process::exit(1);
    }
    if flags == 0 {
        eprintln!("Error: one of --codes, --all, or --market must be specified.");
        std::process::exit(1);
    }

    // Resolve the list of stock codes to update
    let db = Database::open(&cli.db)?;
    let client = build_client();
    let from_str = from_opt.as_deref();

    let (codes, mode_label) = if *market {
        let codes = sync_stock_list(&db, &client).await?;
        (codes, "market")
    } else if *all {
        let kline_dao = KlineDao::new(&db.conn);
        let codes = kline_dao.distinct_codes(&db_period)?;
        if codes.is_empty() {
            eprintln!("No stocks found in database. Run 'update --market' first, or pass --codes.");
            return Ok(());
        }
        (codes, "all")
    } else if let Some(code_str) = codes_opt {
        let codes: Vec<String> = code_str.split(',').map(|s| s.trim().to_string()).collect();
        (codes, "codes")
    } else {
        unreachable!()
    };

    println!("Updating {} stock(s) ({})...", codes.len(), mode_label);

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
    let target = match mode_label {
        "market" => "market".to_string(),
        "all" => "all".to_string(),
        "codes" => codes_opt.clone().unwrap_or_else(|| codes.join(",")),
        _ => codes.join(","),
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
