use rusqlite::{params, Connection};

#[derive(Debug, Clone)]
pub struct KlineRow {
    pub code: String,
    pub date: String,
    pub open: f64,
    pub close: f64,
    pub high: f64,
    pub low: f64,
    pub volume: f64,
    pub turnover: f64,
    pub change_pct: f64,
    pub amplitude: f64,
    pub change_amt: f64,
    pub turnover_rate: f64,
}

#[derive(Debug, Clone)]
pub enum Period {
    Daily,
    Weekly,
    Monthly,
}

impl Period {
    pub(crate) fn table_name(&self) -> &'static str {
        match self {
            Period::Daily => "kline_daily",
            Period::Weekly => "kline_weekly",
            Period::Monthly => "kline_monthly",
        }
    }
}

pub struct KlineDao<'a> {
    conn: &'a Connection,
}

fn row_mapper() -> impl Fn(&rusqlite::Row<'_>) -> rusqlite::Result<KlineRow> {
    |row| {
        Ok(KlineRow {
            code: row.get(0)?,
            date: row.get(1)?,
            open: row.get(2)?,
            close: row.get(3)?,
            high: row.get(4)?,
            low: row.get(5)?,
            volume: row.get(6)?,
            turnover: row.get(7)?,
            change_pct: row.get(8)?,
            amplitude: row.get(9)?,
            change_amt: row.get(10)?,
            turnover_rate: row.get(11)?,
        })
    }
}

impl<'a> KlineDao<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    pub fn upsert(&self, period: &Period, kline: &KlineRow) -> anyhow::Result<()> {
        let table = period.table_name();
        let sql = format!(
            "INSERT OR REPLACE INTO {} (code, date, open, close, high, low, volume, turnover, change_pct, amplitude, change_amt, turnover_rate)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12)",
            table
        );
        self.conn.execute(
            &sql,
            params![
                kline.code,
                kline.date,
                kline.open,
                kline.close,
                kline.high,
                kline.low,
                kline.volume,
                kline.turnover,
                kline.change_pct,
                kline.amplitude,
                kline.change_amt,
                kline.turnover_rate,
            ],
        )?;
        Ok(())
    }

    pub fn bulk_upsert(&self, period: &Period, klines: &[KlineRow]) -> anyhow::Result<usize> {
        let table = period.table_name();
        let sql = format!(
            "INSERT OR REPLACE INTO {} (code, date, open, close, high, low, volume, turnover, change_pct, amplitude, change_amt, turnover_rate)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12)",
            table
        );
        let tx = self.conn.unchecked_transaction()?;
        let mut count = 0;
        for k in klines {
            tx.execute(
                &sql,
                params![
                    k.code,
                    k.date,
                    k.open,
                    k.close,
                    k.high,
                    k.low,
                    k.volume,
                    k.turnover,
                    k.change_pct,
                    k.amplitude,
                    k.change_amt,
                    k.turnover_rate,
                ],
            )?;
            count += 1;
        }
        tx.commit()?;
        Ok(count)
    }

    pub fn get_latest_date(&self, code: &str, period: &Period) -> anyhow::Result<Option<String>> {
        let table = period.table_name();
        let sql = format!("SELECT MAX(date) FROM {} WHERE code = ?1", table);
        let result: Option<String> = self
            .conn
            .query_row(&sql, params![code], |row| row.get(0))?;
        Ok(result)
    }

    pub fn get_klines(
        &self,
        code: &str,
        period: &Period,
        from: Option<&str>,
        to: Option<&str>,
    ) -> anyhow::Result<Vec<KlineRow>> {
        let table = period.table_name();
        let mut sql = format!("SELECT code, date, open, close, high, low, volume, turnover, change_pct, amplitude, change_amt, turnover_rate FROM {} WHERE code = ?1", table);
        if from.is_some() {
            sql.push_str(" AND date >= ?2");
        }
        if to.is_some() {
            sql.push_str(" AND date <= ?3");
        }
        sql.push_str(" ORDER BY date ASC");

        let mut stmt = self.conn.prepare(&sql)?;

        let rows = match (from, to) {
            (Some(f), Some(t)) => stmt.query_map(params![code.to_string(), f.to_string(), t.to_string()], row_mapper())?,
            (Some(f), None) => stmt.query_map(params![code.to_string(), f.to_string()], row_mapper())?,
            (None, Some(t)) => stmt.query_map(params![code.to_string(), "".to_string(), t.to_string()], row_mapper())?,
            (None, None) => stmt.query_map(params![code.to_string()], row_mapper())?,
        };

        let mut result = Vec::new();
        for r in rows {
            result.push(r?);
        }
        Ok(result)
    }

    pub fn count(&self, period: &Period, code: Option<&str>) -> anyhow::Result<i64> {
        let table = period.table_name();
        let count: i64 = match code {
            Some(c) => {
                let sql = format!("SELECT COUNT(*) FROM {} WHERE code = ?1", table);
                self.conn.query_row(&sql, params![c], |row| row.get(0))?
            }
            None => {
                let sql = format!("SELECT COUNT(*) FROM {}", table);
                self.conn.query_row(&sql, [], |row| row.get(0))?
            }
        };
        Ok(count)
    }

    /// All distinct stock codes present in the kline table.
    pub fn distinct_codes(&self, period: &Period) -> anyhow::Result<Vec<String>> {
        let table = period.table_name();
        let mut stmt = self
            .conn
            .prepare(&format!("SELECT DISTINCT code FROM {}", table))?;
        let rows = stmt.query_map([], |row| row.get::<usize, String>(0))?;
        let mut out = Vec::new();
        for r in rows {
            out.push(r?);
        }
        Ok(out)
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

    fn sample_kline(code: &str, date: &str, close: f64) -> KlineRow {
        KlineRow {
            code: code.to_string(),
            date: date.to_string(),
            open: close - 0.5,
            close,
            high: close + 1.0,
            low: close - 1.0,
            volume: 100000.0,
            turnover: 1000000.0,
            change_pct: 2.0,
            amplitude: 2.5,
            change_amt: 0.5,
            turnover_rate: 1.5,
        }
    }

    #[test]
    fn upsert_and_get_latest_date() {
        let db = setup_db();
        let dao = KlineDao::new(&db.conn);
        let period = Period::Daily;

        // Empty db returns None
        assert_eq!(dao.get_latest_date("000001", &period).unwrap(), None);

        // Insert one kline
        dao.upsert(&period, &sample_kline("000001", "2026-01-05", 10.0))
            .unwrap();
        assert_eq!(
            dao.get_latest_date("000001", &period).unwrap(),
            Some("2026-01-05".to_string())
        );

        // Insert older date - latest shouldn't change
        dao.upsert(&period, &sample_kline("000001", "2026-01-02", 9.0))
            .unwrap();
        assert_eq!(
            dao.get_latest_date("000001", &period).unwrap(),
            Some("2026-01-05".to_string())
        );

        // Insert newer date - latest updates
        dao.upsert(&period, &sample_kline("000001", "2026-01-06", 11.0))
            .unwrap();
        assert_eq!(
            dao.get_latest_date("000001", &period).unwrap(),
            Some("2026-01-06".to_string())
        );
    }

    #[test]
    fn upsert_replaces_existing() {
        let db = setup_db();
        let dao = KlineDao::new(&db.conn);
        let period = Period::Daily;

        let mut k = sample_kline("000001", "2026-01-05", 10.0);
        dao.upsert(&period, &k).unwrap();
        assert_eq!(dao.count(&period, Some("000001")).unwrap(), 1);

        // Upsert same date with different close
        k.close = 10.5;
        dao.upsert(&period, &k).unwrap();
        assert_eq!(dao.count(&period, Some("000001")).unwrap(), 1);

        let klines = dao.get_klines("000001", &period, None, None).unwrap();
        assert!((klines[0].close - 10.5).abs() < f64::EPSILON);
    }

    #[test]
    fn bulk_upsert_inserts_all() {
        let db = setup_db();
        let dao = KlineDao::new(&db.conn);
        let period = Period::Daily;

        let klines = vec![
            sample_kline("000001", "2026-01-02", 9.0),
            sample_kline("000001", "2026-01-05", 10.0),
            sample_kline("000001", "2026-01-06", 11.0),
        ];
        let count = dao.bulk_upsert(&period, &klines).unwrap();
        assert_eq!(count, 3);
        assert_eq!(dao.count(&period, Some("000001")).unwrap(), 3);
    }

    #[test]
    fn get_klines_with_date_range() {
        let db = setup_db();
        let dao = KlineDao::new(&db.conn);
        let period = Period::Daily;

        let klines = vec![
            sample_kline("000001", "2026-01-02", 9.0),
            sample_kline("000001", "2026-01-05", 10.0),
            sample_kline("000001", "2026-01-06", 11.0),
            sample_kline("000001", "2026-01-07", 12.0),
        ];
        dao.bulk_upsert(&period, &klines).unwrap();

        // Get all
        let all = dao.get_klines("000001", &period, None, None).unwrap();
        assert_eq!(all.len(), 4);

        // Get with from
        let from = dao
            .get_klines("000001", &period, Some("2026-01-05"), None)
            .unwrap();
        assert_eq!(from.len(), 3);
        assert_eq!(from[0].date, "2026-01-05");

        // Get with to
        let to = dao
            .get_klines("000001", &period, None, Some("2026-01-05"))
            .unwrap();
        assert_eq!(to.len(), 2);

        // Get with both
        let range = dao
            .get_klines("000001", &period, Some("2026-01-05"), Some("2026-01-06"))
            .unwrap();
        assert_eq!(range.len(), 2);
        assert_eq!(range[0].date, "2026-01-05");
        assert_eq!(range[1].date, "2026-01-06");
    }

    #[test]
    fn different_periods_are_isolated() {
        let db = setup_db();
        let dao = KlineDao::new(&db.conn);

        dao.upsert(&Period::Daily, &sample_kline("000001", "2026-01-05", 10.0))
            .unwrap();
        dao.upsert(&Period::Weekly, &sample_kline("000001", "2026-01-03", 10.0))
            .unwrap();

        assert_eq!(dao.count(&Period::Daily, None).unwrap(), 1);
        assert_eq!(dao.count(&Period::Weekly, None).unwrap(), 1);
        assert_eq!(dao.count(&Period::Monthly, None).unwrap(), 0);
    }
}
