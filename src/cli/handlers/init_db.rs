use crate::cli::args::Cli;

pub fn handle(cli: &Cli) -> anyhow::Result<()> {
    let db = crate::db::Database::open(&cli.db)?;
    db.init_schema()?;
    println!("Database initialized at '{}'", cli.db);
    Ok(())
}
