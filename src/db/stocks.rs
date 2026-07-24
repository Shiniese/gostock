use rusqlite::{params, Connection};

#[derive(Debug, Clone)]
pub struct StockRow {
    pub code: String,
    pub name: String,
    pub market: i64,
    pub list_date: Option<String>,
    pub last_quote: Option<String>,
}

pub struct StocksDao<'a> {
    conn: &'a Connection,
}

impl<'a> StocksDao<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    pub fn upsert(&self, stock: &StockRow) -> anyhow::Result<()> {
        self.conn.execute(
            "INSERT OR REPLACE INTO stocks (code, name, market, list_date, last_quote, updated_at)
             VALUES (?1, ?2, ?3, ?4, ?5, datetime('now', 'localtime'))",
            params![
                stock.code,
                stock.name,
                stock.market,
                stock.list_date,
                stock.last_quote,
            ],
        )?;
        Ok(())
    }
    
    pub fn bulk_upsert(&self, stocks: &[StockRow]) -> anyhow::Result<usize> {
        let tx = self.conn.unchecked_transaction()?;
        
        {
            let mut stmt = tx.prepare(
                "INSERT OR REPLACE INTO stocks (code, name, market, list_date, last_quote, updated_at)
                 VALUES (?1, ?2, ?3, ?4, ?5, datetime('now', 'localtime'))"
            )?;
            
            for stock in stocks {
                stmt.execute(params![
                    stock.code,
                    stock.name,
                    stock.market,
                    stock.list_date,
                    stock.last_quote,
                ])?;
            }
        }
        
        tx.commit()?;
        Ok(stocks.len())
    }

    pub fn get(&self, code: &str) -> anyhow::Result<Option<StockRow>> {
        let result = self.conn.query_row(
            "SELECT code, name, market, list_date, last_quote FROM stocks WHERE code = ?1",
            params![code],
            |row| {
                Ok(StockRow {
                    code: row.get(0)?,
                    name: row.get(1)?,
                    market: row.get(2)?,
                    list_date: row.get(3)?,
                    last_quote: row.get(4)?,
                })
            },
        );
        match result {
            Ok(row) => Ok(Some(row)),
            Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
            Err(e) => Err(e.into()),
        }
    }

    pub fn list_all_codes(&self) -> anyhow::Result<Vec<String>> {
        let mut stmt = self
            .conn
            .prepare("SELECT code FROM stocks ORDER BY code")?;
        let rows = stmt.query_map([], |row| row.get::<_, String>(0))?;
        let mut result = Vec::new();
        for r in rows {
            result.push(r?);
        }
        Ok(result)
    }

    pub fn count(&self) -> anyhow::Result<i64> {
        let count: i64 = self
            .conn
            .query_row("SELECT COUNT(*) FROM stocks", [], |row| row.get(0))?;
        Ok(count)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::db::Database;

    fn setup_db() -> Database {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        db
    }

    fn sample_stock(code: &str, name: &str, market: i64) -> StockRow {
        StockRow {
            code: code.to_string(),
            name: name.to_string(),
            market,
            list_date: Some("2020-01-01".to_string()),
            last_quote: None,
        }
    }

    #[test]
    fn upsert_and_get() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);

        let stock = sample_stock("000001", "平安银行", 0);
        dao.upsert(&stock).unwrap();

        let got = dao.get("000001").unwrap();
        assert!(got.is_some());
        let got = got.unwrap();
        assert_eq!(got.code, "000001");
        assert_eq!(got.name, "平安银行");
        assert_eq!(got.market, 0);
    }

    #[test]
    fn upsert_replaces_existing() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);

        dao.upsert(&sample_stock("000001", "旧名称", 0)).unwrap();
        dao.upsert(&sample_stock("000001", "新名称", 0)).unwrap();

        let got = dao.get("000001").unwrap().unwrap();
        assert_eq!(got.name, "新名称");
        assert_eq!(dao.count().unwrap(), 1);
    }

    #[test]
    fn list_all_codes() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);

        dao.upsert(&sample_stock("000001", "A", 0)).unwrap();
        dao.upsert(&sample_stock("600000", "B", 1)).unwrap();
        dao.upsert(&sample_stock("000002", "C", 0)).unwrap();

        let codes = dao.list_all_codes().unwrap();
        assert_eq!(codes.len(), 3);
        assert_eq!(codes[0], "000001");
        assert_eq!(codes[1], "000002");
        assert_eq!(codes[2], "600000");
    }

    #[test]
    fn get_nonexistent_returns_none() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);
        assert!(dao.get("999999").unwrap().is_none());
    }
    
    #[test]
    fn bulk_upsert_inserts_multiple_stocks() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);
        
        let stocks = vec![
            sample_stock("000001", "平安银行", 0),
            sample_stock("600000", "浦发银行", 1),
            sample_stock("000002", "万科A", 0),
        ];
        
        let count = dao.bulk_upsert(&stocks).unwrap();
        assert_eq!(count, 3);
        assert_eq!(dao.count().unwrap(), 3);
        
        let codes = dao.list_all_codes().unwrap();
        assert_eq!(codes, vec!["000001".to_string(), "000002".to_string(), "600000".to_string()]);
    }
    
    #[test]
    fn upsert_records_local_time() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);

        let stock = sample_stock("000001", "平安银行", 0);
        dao.upsert(&stock).unwrap();

        let now = chrono::Local::now();
        let local_date = now.format("%Y-%m-%d").to_string();
        let local_hour = now.format("%H").to_string();

        let updated_at: String = db
            .conn
            .query_row(
                "SELECT updated_at FROM stocks WHERE code = '000001'",
                [],
                |row| row.get(0),
            )
            .unwrap();

        assert!(
            updated_at.starts_with(&local_date),
            "expected updated_at '{}' to start with local date '{}'",
            updated_at,
            local_date
        );

        let stored_hour = &updated_at[11..13];
        let diff = (stored_hour.parse::<i32>().unwrap() - local_hour.parse::<i32>().unwrap()).abs();
        assert!(
            diff <= 1,
            "stored hour '{}' differs too much from local hour '{}'",
            stored_hour,
            local_hour
        );
    }

    #[test]
    fn bulk_upsert_updates_existing_stocks() {
        let db = setup_db();
        let dao = StocksDao::new(&db.conn);
        
        // Insert initial data
        dao.upsert(&sample_stock("000001", "旧名称", 0)).unwrap();
        
        // Bulk upsert with updated name
        let stocks = vec![
            sample_stock("000001", "新名称", 0),
            sample_stock("600000", "浦发银行", 1),
        ];
        
        let count = dao.bulk_upsert(&stocks).unwrap();
        assert_eq!(count, 2);
        assert_eq!(dao.count().unwrap(), 2);
        
        let stock = dao.get("000001").unwrap().unwrap();
        assert_eq!(stock.name, "新名称");
    }
}
