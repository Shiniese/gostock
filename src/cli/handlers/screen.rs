use crate::cli::args::{Cli, Commands, OutputFormat};
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::screen::{collect_candidates, screen, ScreenCandidate, ScreenFilter};
use crate::service::fetch::{cli_period_to_db, log_sync};

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let (period, sort_by, limit, output) = if let Commands::Screen {
        period,
        sort_by,
        limit,
        output,
        ..
    } = &cli.command
    {
        (*period, sort_by.clone(), *limit, *output)
    } else {
        unreachable!("screen handler called for non-screen command")
    };

    let filter = build_filter(&cli.command);

    let db = Database::open(&cli.db)?;
    let db_period = cli_period_to_db(&period);

    let candidates = collect_candidates(&db, &db_period)?;
    if candidates.is_empty() {
        eprintln!("No indicator data. Run 'calc' first.");
        std::process::exit(1);
    }

    let mut matched = screen(&candidates, &filter);

    if let Some(field) = &sort_by {
        sort_results(&mut matched, field);
    }

    if let Some(n) = limit {
        matched.truncate(n);
    }

    print_results(&matched, output);

    log_sync(
        &db,
        &SyncLogEntry {
            command: "screen".to_string(),
            target: format!("{:?}", period),
            status: if matched.is_empty() { "no_match" } else { "success" }.to_string(),
            count: matched.len() as i64,
            message: format!("candidates: {}", candidates.len()),
        },
    )?;

    Ok(())
}

fn build_filter(cmd: &Commands) -> ScreenFilter {
    if let Commands::Screen {
        rsi_below,
        rsi_above,
        macd_golden_cross,
        macd_death_cross,
        macdh_above,
        macdh_below,
        boll_touch_ub,
        boll_touch_lb,
        kdj_golden_cross,
        kdj_death_cross,
        cci_cross_above,
        cci_cross_below,
        close_above_ma20,
        close_below_ma20,
        volume_ratio_above,
        change_pct_above,
        change_pct_below,
        ..
    } = cmd
    {
        ScreenFilter {
            rsi_below: *rsi_below,
            rsi_above: *rsi_above,
            macd_golden_cross: *macd_golden_cross,
            macd_death_cross: *macd_death_cross,
            macdh_above: *macdh_above,
            macdh_below: *macdh_below,
            boll_touch_ub: *boll_touch_ub,
            boll_touch_lb: *boll_touch_lb,
            kdj_golden_cross: *kdj_golden_cross,
            kdj_death_cross: *kdj_death_cross,
            cci_cross_above: *cci_cross_above,
            cci_cross_below: *cci_cross_below,
            close_above_ma20: *close_above_ma20,
            close_below_ma20: *close_below_ma20,
            volume_ratio_above: *volume_ratio_above,
            change_pct_above: *change_pct_above,
            change_pct_below: *change_pct_below,
        }
    } else {
        ScreenFilter::default()
    }
}

pub(crate) fn sort_results(matched: &mut [ScreenCandidate], field: &str) {
    matched.sort_by(|a, b| {
        let va = field_value(a, field);
        let vb = field_value(b, field);
        va.partial_cmp(&vb).unwrap_or(std::cmp::Ordering::Equal)
    });
}

fn field_value(c: &ScreenCandidate, field: &str) -> f64 {
    match field {
        "rsi" => c.ind.rsi,
        "macd" => c.ind.macd,
        "cci" => c.ind.cci,
        "close" => c.kline.close,
        "change_pct" => c.kline.change_pct,
        "volume" => c.kline.volume,
        "ma20" => c.ind.ma20,
        _ => c.ind.rsi,
    }
}

pub(crate) fn print_results(matched: &[ScreenCandidate], output: OutputFormat) {
    match output {
        OutputFormat::Json => {
            let arr: Vec<serde_json::Value> = matched
                .iter()
                .map(|c| {
                    serde_json::json!({
                        "code": c.code,
                        "date": c.date,
                        "close": c.kline.close,
                        "change_pct": c.kline.change_pct,
                        "volume": c.kline.volume,
                        "macd": c.ind.macd,
                        "macds": c.ind.macds,
                        "macdh": c.ind.macdh,
                        "rsi": c.ind.rsi,
                        "kdjk": c.ind.kdjk,
                        "kdjd": c.ind.kdjd,
                        "cci": c.ind.cci,
                        "ma20": c.ind.ma20,
                        "boll_ub": c.ind.boll_ub,
                        "boll_lb": c.ind.boll_lb,
                    })
                })
                .collect();
            println!("{}", serde_json::to_string_pretty(&arr).unwrap());
        }
        OutputFormat::Csv => {
            println!("code,date,close,change_pct,volume,macd,macds,macdh,rsi,kdjk,kdjd,cci,ma20,boll_ub,boll_lb");
            for c in matched {
                println!(
                    "{},{},{},{},{},{},{},{},{},{},{},{},{},{},{}",
                    c.code,
                    c.date,
                    c.kline.close,
                    c.kline.change_pct,
                    c.kline.volume,
                    c.ind.macd,
                    c.ind.macds,
                    c.ind.macdh,
                    c.ind.rsi,
                    c.ind.kdjk,
                    c.ind.kdjd,
                    c.ind.cci,
                    c.ind.ma20,
                    c.ind.boll_ub,
                    c.ind.boll_lb,
                );
            }
        }
        OutputFormat::Table => {
            println!(
                "{:<8} {:<12} {:>8} {:>8} {:>12} {:>8} {:>8} {:>8} {:>8}",
                "CODE", "DATE", "CLOSE", "CHG%", "VOLUME", "MACD", "RSI", "KDJK", "CCI"
            );
            for c in matched {
                println!(
                    "{:<8} {:<12} {:>8.2} {:>8.2} {:>12.0} {:>8.3} {:>8.1} {:>8.1} {:>8.1}",
                    c.code,
                    c.date,
                    c.kline.close,
                    c.kline.change_pct,
                    c.kline.volume,
                    c.ind.macd,
                    c.ind.rsi,
                    c.ind.kdjk,
                    c.ind.cci,
                );
            }
        }
    }
    println!("\nMatched {} stock(s).", matched.len());
}
