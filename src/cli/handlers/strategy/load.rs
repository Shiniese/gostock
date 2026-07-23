use crate::cli::args::{Cli, Commands, StrategyCommands};
use crate::db::strategies::StrategyDao;
use crate::db::Database;

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let name = if let Commands::Strategy { subcommand } = &cli.command {
        if let StrategyCommands::Load { name } = subcommand {
            name.clone()
        } else {
            unreachable!()
        }
    } else {
        unreachable!()
    };

    let db = Database::open(&cli.db)?;
    let dao = StrategyDao::new(&db.conn);
    match dao.get(&name)? {
        Some(s) => {
            println!("Strategy: {}", s.name);
            if let Some(d) = &s.description {
                println!("Description: {}", d);
            }
            println!("Filters:");
            for f in &s.filters {
                println!("  - {}", f);
            }
        }
        None => {
            eprintln!("Strategy '{}' not found.", name);
            std::process::exit(1);
        }
    }
    Ok(())
}
