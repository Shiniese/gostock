use crate::cli::args::Cli;
use crate::db::strategies::StrategyDao;
use crate::db::Database;

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let db = Database::open(&cli.db)?;
    let dao = StrategyDao::new(&db.conn);
    let all = dao.list()?;
    if all.is_empty() {
        println!("No saved strategies.");
        return Ok(());
    }
    println!("{:<20} {:<6} DESCRIPTION", "NAME", "FILTERS");
    for s in &all {
        println!(
            "{:<20} {:<6} {}",
            s.name,
            s.filters.len(),
            s.description.clone().unwrap_or_default()
        );
    }
    Ok(())
}
