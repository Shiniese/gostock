pub mod args;
pub mod handlers;

use args::Cli;
use clap::Parser;

pub async fn run() -> anyhow::Result<()> {
    let cli = Cli::parse();

    match &cli.command {
        args::Commands::InitDb => handlers::init_db::handle(&cli)?,
        args::Commands::Update { .. } => handlers::update::handle(&cli).await?,
        args::Commands::Calc { .. } => handlers::calc::handle(&cli).await?,
        args::Commands::Screen { .. } => handlers::screen::handle(&cli)?,
        args::Commands::Export { .. } => handlers::export::handle(&cli)?,
        args::Commands::Strategy { subcommand } => match subcommand {
            args::StrategyCommands::Save { .. } => handlers::strategy::save::handle(&cli)?,
            args::StrategyCommands::Load { .. } => handlers::strategy::load::handle(&cli)?,
            args::StrategyCommands::List => handlers::strategy::list::handle(&cli)?,
            args::StrategyCommands::Delete { .. } => handlers::strategy::delete::handle(&cli)?,
            args::StrategyCommands::Run { .. } => handlers::strategy::run::handle(&cli)?,
        },
    }

    Ok(())
}
