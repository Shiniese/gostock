use crate::cli::args::{Cli, Commands, StrategyCommands};
use crate::cli::handlers::screen::print_results;
use crate::db::kline::Period;
use crate::db::strategies::StrategyDao;
use crate::db::Database;
use crate::service::screen::{collect_candidates, parse_filters, screen};

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let (name, output, limit) = if let Commands::Strategy { subcommand } = &cli.command {
        if let StrategyCommands::Run { name, output, limit } = subcommand {
            (name.clone(), *output, *limit)
        } else {
            unreachable!()
        }
    } else {
        unreachable!()
    };

    let db = Database::open(&cli.db)?;
    let dao = StrategyDao::new(&db.conn);
    let strategy = match dao.get(&name)? {
        Some(s) => s,
        None => {
            eprintln!("Strategy '{}' not found.", name);
            std::process::exit(1);
        }
    };

    let filter = parse_filters(&strategy.filters);
    let candidates = collect_candidates(&db, &Period::Daily)?;
    if candidates.is_empty() {
        eprintln!("No indicator data. Run 'calc' first.");
        std::process::exit(1);
    }

    let mut matched = screen(&candidates, &filter);
    if let Some(n) = limit {
        matched.truncate(n);
    }
    print_results(&matched, output);
    Ok(())
}
