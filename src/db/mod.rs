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
        conn.execute_batch(
            "PRAGMA auto_vacuum = INCREMENTAL;
             PRAGMA journal_mode = WAL;
             PRAGMA synchronous = NORMAL;
             PRAGMA cache_size = -20000;
             PRAGMA temp_store = MEMORY;"
        )?;
        Ok(Self { conn })
    }

    pub fn open_in_memory() -> anyhow::Result<Self> {
        let conn = Connection::open_in_memory()?;
        conn.execute_batch(
            "PRAGMA synchronous = NORMAL;
             PRAGMA cache_size = -20000;
             PRAGMA temp_store = MEMORY;"
        )?;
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

    #[test]
    fn pragmas_set_correctly() {
        // Use a temp file so WAL mode is persisted
        let dir = std::env::temp_dir();
        let path = dir.join(format!("rustock_test_pragmas_{}.db", std::process::id()));
        let _ = std::fs::remove_file(&path);

        let db = Database::open(path.to_str().unwrap()).unwrap();
        db.init_schema().unwrap();

        let journal_mode: String = db
            .conn
            .query_row("PRAGMA journal_mode", [], |row| row.get(0))
            .unwrap();
        assert_eq!(journal_mode.to_lowercase(), "wal");

        let synchronous: i32 = db
            .conn
            .query_row("PRAGMA synchronous", [], |row| row.get(0))
            .unwrap();
        assert_eq!(synchronous, 1); // NORMAL = 1

        let cache_size: i32 = db
            .conn
            .query_row("PRAGMA cache_size", [], |row| row.get(0))
            .unwrap();
        assert!(cache_size < 0, "cache_size should be negative (KB units)");

        let auto_vacuum: i32 = db
            .conn
            .query_row("PRAGMA auto_vacuum", [], |row| row.get(0))
            .unwrap();
        assert_eq!(auto_vacuum, 2); // INCREMENTAL = 2

        let _ = std::fs::remove_file(&path);
    }
}
