use crate::cli::args::{Cli, Commands, StrategyCommands};
use crate::db::strategies::{Strategy, StrategyDao};
use crate::db::Database;

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let (name, description, filters) = if let Commands::Strategy { subcommand } = &cli.command {
        if let StrategyCommands::Save {
            name,
            description,
            filters,
        } = subcommand
        {
            (name.clone(), description.clone(), filters.clone())
        } else {
            unreachable!()
        }
    } else {
        unreachable!()
    };

    if filters.is_empty() {
        eprintln!("No filters provided. Pass filter specs, e.g. rsi_below=30 macd_golden_cross");
        std::process::exit(1);
    }

    let db = Database::open(&cli.db)?;
    let dao = StrategyDao::new(&db.conn);
    let s = Strategy {
        name: name.clone(),
        filters,
        description,
    };
    dao.save(&s)?;
    println!("Saved strategy '{}'.", name);
    Ok(())
}
