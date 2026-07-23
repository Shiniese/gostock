pub mod schema;
pub mod kline;
pub mod stocks;
pub mod sync_log;
pub mod indicators;
pub mod strategies;

use rusqlite::Connection;

pub struct Database {
    pub conn: Connection,
}

impl Database {
    pub fn open(path: &str) -> anyhow::Result<Self> {
        let conn = Connection::open(path)?;
        Ok(Self { conn })
    }

    pub fn open_in_memory() -> anyhow::Result<Self> {
        let conn = Connection::open_in_memory()?;
        Ok(Self { conn })
    }

    pub fn init_schema(&self) -> anyhow::Result<()> {
        self.conn.execute_batch(schema::SCHEMA)?;
        Ok(())
    }

    pub fn table_exists(&self, table_name: &str) -> anyhow::Result<bool> {
        let count: i64 = self.conn.query_row(
            "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
            rusqlite::params![table_name],
            |row| row.get(0),
        )?;
        Ok(count > 0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn init_schema_creates_all_tables() {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();

        let expected_tables = [
            "stocks",
            "kline_daily",
            "kline_weekly",
            "kline_monthly",
            "indicators_daily",
            "indicators_weekly",
            "indicators_monthly",
            "strategies",
            "sync_log",
        ];

        for table in &expected_tables {
            assert!(
                db.table_exists(table).unwrap(),
                "Table '{}' should exist after init_schema",
                table
            );
        }
    }

    #[test]
    fn init_schema_is_idempotent() {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        // Should not error on second call
        db.init_schema().unwrap();
        assert!(db.table_exists("stocks").unwrap());
    }
}
