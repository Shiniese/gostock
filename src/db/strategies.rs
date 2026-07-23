use rusqlite::{params, Connection};
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Strategy {
    pub name: String,
    pub filters: Vec<String>,
    pub description: Option<String>,
}

pub struct StrategyDao<'a> {
    conn: &'a Connection,
}

impl<'a> StrategyDao<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    pub fn save(&self, strategy: &Strategy) -> anyhow::Result<()> {
        let filters_json = serde_json::to_string(&strategy.filters)?;
        self.conn.execute(
            "INSERT OR REPLACE INTO strategies (name, filters, description) VALUES (?1, ?2, ?3)",
            params![strategy.name, filters_json, strategy.description],
        )?;
        Ok(())
    }

    pub fn get(&self, name: &str) -> anyhow::Result<Option<Strategy>> {
        let mut stmt = self
            .conn
            .prepare("SELECT name, filters, description FROM strategies WHERE name = ?1")?;
        let mut rows = stmt.query_map(params![name], |row| {
            let name: String = row.get(0)?;
            let filters_json: String = row.get(1)?;
            let description: Option<String> = row.get(2)?;
            let filters: Vec<String> = serde_json::from_str(&filters_json)
                .unwrap_or_default();
            Ok(Strategy {
                name,
                filters,
                description,
            })
        })?;
        match rows.next() {
            Some(r) => Ok(Some(r?)),
            None => Ok(None),
        }
    }

    pub fn list(&self) -> anyhow::Result<Vec<Strategy>> {
        let mut stmt = self
            .conn
            .prepare("SELECT name, filters, description FROM strategies ORDER BY name")?;
        let rows = stmt.query_map([], |row| {
            let name: String = row.get(0)?;
            let filters_json: String = row.get(1)?;
            let description: Option<String> = row.get(2)?;
            let filters: Vec<String> = serde_json::from_str(&filters_json)
                .unwrap_or_default();
            Ok(Strategy {
                name,
                filters,
                description,
            })
        })?;
        let mut out = Vec::new();
        for r in rows {
            out.push(r?);
        }
        Ok(out)
    }

    pub fn delete(&self, name: &str) -> anyhow::Result<bool> {
        let n = self
            .conn
            .execute("DELETE FROM strategies WHERE name = ?1", params![name])?;
        Ok(n > 0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::db::Database;

    fn setup() -> Database {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        db
    }

    #[test]
    fn save_and_get() {
        let db = setup();
        let dao = StrategyDao::new(&db.conn);
        let s = Strategy {
            name: "low_rsi".to_string(),
            filters: vec!["rsi_below=30".to_string(), "close_above_ma20".to_string()],
            description: Some("Oversold".to_string()),
        };
        dao.save(&s).unwrap();
        let got = dao.get("low_rsi").unwrap().unwrap();
        assert_eq!(got.name, "low_rsi");
        assert_eq!(got.filters.len(), 2);
        assert_eq!(got.description.unwrap(), "Oversold");
    }

    #[test]
    fn save_replaces_existing() {
        let db = setup();
        let dao = StrategyDao::new(&db.conn);
        dao.save(&Strategy {
            name: "x".to_string(),
            filters: vec!["rsi_below=30".to_string()],
            description: None,
        })
        .unwrap();
        dao.save(&Strategy {
            name: "x".to_string(),
            filters: vec!["rsi_above=70".to_string()],
            description: None,
        })
        .unwrap();
        let got = dao.get("x").unwrap().unwrap();
        assert_eq!(got.filters, vec!["rsi_above=70".to_string()]);
    }

    #[test]
    fn list_and_delete() {
        let db = setup();
        let dao = StrategyDao::new(&db.conn);
        dao.save(&Strategy {
            name: "a".to_string(),
            filters: vec![],
            description: None,
        })
        .unwrap();
        dao.save(&Strategy {
            name: "b".to_string(),
            filters: vec![],
            description: None,
        })
        .unwrap();
        let all = dao.list().unwrap();
        assert_eq!(all.len(), 2);
        assert!(dao.delete("a").unwrap());
        assert!(!dao.delete("a").unwrap());
        assert_eq!(dao.list().unwrap().len(), 1);
    }

    #[test]
    fn get_missing_returns_none() {
        let db = setup();
        let dao = StrategyDao::new(&db.conn);
        assert!(dao.get("nope").unwrap().is_none());
    }
}
