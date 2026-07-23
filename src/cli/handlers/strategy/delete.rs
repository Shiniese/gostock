use crate::cli::args::{Cli, Commands, StrategyCommands};
use crate::db::strategies::StrategyDao;
use crate::db::Database;

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let name = if let Commands::Strategy { subcommand } = &cli.command {
        if let StrategyCommands::Delete { name } = subcommand {
            name.clone()
        } else {
            unreachable!()
        }
    } else {
        unreachable!()
    };

    let db = Database::open(&cli.db)?;
    let dao = StrategyDao::new(&db.conn);
    if dao.delete(&name)? {
        println!("Deleted strategy '{}'.", name);
    } else {
        eprintln!("Strategy '{}' not found.", name);
        std::process::exit(1);
    }
    Ok(())
}
