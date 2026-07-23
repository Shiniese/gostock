use crate::cli::args::{Cli, Commands, OutputFormat};
use crate::db::sync_log::SyncLogEntry;
use crate::db::Database;
use crate::service::export::{build_export_rows, write_csv, write_json};
use crate::service::fetch::{cli_period_to_db, log_sync};
use std::fs::File;
use std::io::{BufWriter, Write};

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let (codes_opt, all, period, format, output, include_indicators, from, to) = if let Commands::Export {
        codes,
        all,
        period,
        format,
        output,
        include_indicators,
        from,
        to,
    } = &cli.command
    {
        (
            codes.clone(),
            *all,
            *period,
            *format,
            output.clone(),
            *include_indicators,
            from.clone(),
            to.clone(),
        )
    } else {
        unreachable!("export handler called for non-export command")
    };

    let db = Database::open(&cli.db)?;
    let db_period = cli_period_to_db(&period);

    let codes: Vec<String> = if let Some(code_str) = &codes_opt {
        code_str.split(',').map(|s| s.trim().to_string()).collect()
    } else if all {
        Vec::new() // build_export_rows treats empty as all
    } else {
        Vec::new()
    };

    let rows = build_export_rows(&db, &codes, &db_period, from.as_deref(), to.as_deref(), include_indicators)?;

    let mut writer: Box<dyn Write> = match &output {
        Some(path) => Box::new(BufWriter::new(File::create(path)?)),
        None => Box::new(BufWriter::new(std::io::stdout())),
    };

    match format {
        OutputFormat::Json => write_json(&mut writer, &rows, include_indicators)?,
        OutputFormat::Csv | OutputFormat::Table => write_csv(&mut writer, &rows, include_indicators)?,
    }
    writer.flush()?;

    if output.is_none() {
        println!("\nExported {} row(s).", rows.len());
    } else {
        println!("Exported {} row(s) to {}", rows.len(), output.unwrap());
    }

    log_sync(
        &db,
        &SyncLogEntry {
            command: "export".to_string(),
            target: codes_opt.unwrap_or_else(|| if all { "all".to_string() } else { "*".to_string() }),
            status: if rows.is_empty() { "empty" } else { "success" }.to_string(),
            count: rows.len() as i64,
            message: format!("format={:?}, include_indicators={}", format, include_indicators),
        },
    )?;

    Ok(())
}
