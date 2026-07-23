mod crawler;
mod indicators;
mod model;
mod db;
mod cli;
mod service;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    cli::run().await
}
