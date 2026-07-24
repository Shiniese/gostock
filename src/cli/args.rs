use clap::{Parser, Subcommand, ValueEnum};

#[derive(Debug, Clone, Copy, ValueEnum)]
pub enum OutputFormat {
    Table,
    Csv,
    Json,
}

#[derive(Debug, Clone, Copy, ValueEnum)]
pub enum Period {
    Daily,
    Weekly,
    Monthly,
}

#[derive(Debug, Clone, Copy, ValueEnum)]
pub enum AdjustType {
    None,
    Qfq,
    Hfq,
}

#[derive(Debug, Parser)]
#[command(author, version, about, long_about = None)]
#[command(propagate_version = true)]
pub struct Cli {
    /// SQLite database path
    #[arg(long, default_value = "./rustock.db")]
    pub db: String,

    /// Increase verbosity
    #[arg(short, long, action = clap::ArgAction::Count)]
    pub verbose: u8,

    /// Number of concurrent requests
    #[arg(long, default_value = "10")]
    pub concurrency: usize,

    /// Disable progress bars
    #[arg(long)]
    pub no_progress: bool,

    #[command(subcommand)]
    pub command: Commands,
}

#[derive(Debug, Subcommand)]
pub enum Commands {
    /// Initialize database and schema
    InitDb,

    /// Incremental update K-line data
    Update {
        /// Comma-separated list of stock codes to update
        #[arg(long, name = "CODE1,CODE2...")]
        codes: Option<String>,

        /// Update ALL stocks in the database (already have K-line data)
        #[arg(long)]
        all: bool,

        /// Fetch and update ENTIRE A-share market (upserts stock list first)
        #[arg(long)]
        market: bool,

        /// K-line period
        #[arg(long, value_enum, default_value = "daily")]
        period: Period,

        /// Force update from this date (YYYYMMDD)
        #[arg(long)]
        from: Option<String>,

        /// Price adjustment type
        #[arg(long, value_enum, default_value = "qfq")]
        adjust: AdjustType,
    },

    /// Calculate indicators for existing K-line data
    Calc {
        /// Comma-separated list of stock codes
        #[arg(long, name = "CODE1,CODE2...")]
        codes: Option<String>,

        /// Calculate for ALL stocks
        #[arg(long)]
        all: bool,

        /// K-line period
        #[arg(long, value_enum, default_value = "daily")]
        period: Period,

        /// Recalculate all indicators for full history
        #[arg(long)]
        recalculate_all: bool,
    },

    /// Screen stocks by indicator conditions
    Screen {
        /// K-line period
        #[arg(long, value_enum, default_value = "daily")]
        period: Period,

        /// Sort results by field
        #[arg(long, name = "FIELD")]
        sort_by: Option<String>,

        /// Limit number of results
        #[arg(long)]
        limit: Option<usize>,

        /// Output format
        #[arg(long, value_enum, default_value = "table")]
        output: OutputFormat,

        // --- Filters ---
        #[arg(long)]
        rsi_below: Option<f64>,
        #[arg(long)]
        rsi_above: Option<f64>,

        #[arg(long)]
        macd_golden_cross: bool,
        #[arg(long)]
        macd_death_cross: bool,
        #[arg(long)]
        macdh_above: Option<f64>,
        #[arg(long)]
        macdh_below: Option<f64>,

        #[arg(long)]
        boll_touch_ub: bool,
        #[arg(long)]
        boll_touch_lb: bool,

        #[arg(long)]
        kdj_golden_cross: bool,
        #[arg(long)]
        kdj_death_cross: bool,

        #[arg(long)]
        cci_cross_above: Option<f64>,
        #[arg(long)]
        cci_cross_below: Option<f64>,

        #[arg(long)]
        close_above_ma20: bool,
        #[arg(long)]
        close_below_ma20: bool,

        #[arg(long)]
        volume_ratio_above: Option<f64>,

        #[arg(long)]
        change_pct_above: Option<f64>,
        #[arg(long)]
        change_pct_below: Option<f64>,
    },

    /// Export data to file
    Export {
        /// Comma-separated list of stock codes
        #[arg(long, name = "CODE1,CODE2...")]
        codes: Option<String>,

        /// Export ALL stocks
        #[arg(long)]
        all: bool,

        /// K-line period
        #[arg(long, value_enum, default_value = "daily")]
        period: Period,

        /// Export format
        #[arg(long, value_enum, default_value = "csv")]
        format: OutputFormat,

        /// Output path
        #[arg(long)]
        output: Option<String>,

        /// Include indicator fields in export
        #[arg(long)]
        include_indicators: bool,

        /// Export from this date (YYYY-MM-DD)
        #[arg(long)]
        from: Option<String>,

        /// Export to this date (YYYY-MM-DD)
        #[arg(long)]
        to: Option<String>,
    },

    /// Manage saved strategies
    Strategy {
        #[command(subcommand)]
        subcommand: StrategyCommands,
    },
}

#[derive(Debug, Subcommand)]
pub enum StrategyCommands {
    /// Save current filter conditions as a named strategy
    Save {
        /// Strategy name
        name: String,

        /// Strategy description
        #[arg(long)]
        description: Option<String>,

        /// Filter conditions to save
        filters: Vec<String>,
    },

    /// Show details of a saved strategy
    Load {
        /// Strategy name
        name: String,
    },

    /// List all saved strategies
    List,

    /// Delete a saved strategy
    Delete {
        /// Strategy name
        name: String,
    },

    /// Run a saved strategy
    Run {
        /// Strategy name
        name: String,

        /// Output format
        #[arg(long, value_enum, default_value = "table")]
        output: OutputFormat,

        /// Limit number of results
        #[arg(long)]
        limit: Option<usize>,
    },
}
