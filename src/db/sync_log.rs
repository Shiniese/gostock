use rusqlite::{params, Connection};

#[derive(Debug, Clone)]
pub struct SyncLogEntry {
    pub command: String,
    pub target: String,
    pub status: String, // success/failed/partial
    pub count: i64,
    pub message: String,
}

pub struct SyncLogDao<'a> {
    conn: &'a Connection,
}

impl<'a> SyncLogDao<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    pub fn insert(&self, entry: &SyncLogEntry) -> anyhow::Result<()> {
        self.conn.execute(
            "INSERT INTO sync_log (command, target, status, count, started_at, finished_at, message)
             VALUES (?1, ?2, ?3, ?4, datetime('now', 'localtime'), datetime('now', 'localtime'), ?5)",
            params![entry.command, entry.target, entry.status, entry.count, entry.message],
        )?;
        Ok(())
    }

    pub fn recent(&self, limit: i64) -> anyhow::Result<Vec<SyncLogEntry>> {
        let mut stmt = self.conn.prepare(
            "SELECT command, target, status, count, message FROM sync_log
             ORDER BY id DESC LIMIT ?1",
        )?;
        let rows = stmt.query_map(params![limit], |row| {
            Ok(SyncLogEntry {
                command: row.get(0)?,
                target: row.get(1)?,
                status: row.get(2)?,
                count: row.get(3)?,
                message: row.get(4)?,
            })
        })?;
        let mut result = Vec::new();
        for r in rows {
            result.push(r?);
        }
        Ok(result)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::db::Database;

    #[test]
    fn insert_and_recent() {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        let dao = SyncLogDao::new(&db.conn);

        let entry = SyncLogEntry {
            command: "update".to_string(),
            target: "000001".to_string(),
            status: "success".to_string(),
            count: 100,
            message: "OK".to_string(),
        };
        dao.insert(&entry).unwrap();

        let recent = dao.recent(10).unwrap();
        assert_eq!(recent.len(), 1);
        assert_eq!(recent[0].command, "update");
        assert_eq!(recent[0].target, "000001");
        assert_eq!(recent[0].status, "success");
        assert_eq!(recent[0].count, 100);
    }

    #[test]
    fn insert_records_local_time() {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        let dao = SyncLogDao::new(&db.conn);

        let entry = SyncLogEntry {
            command: "update".to_string(),
            target: "000001".to_string(),
            status: "success".to_string(),
            count: 100,
            message: "OK".to_string(),
        };
        dao.insert(&entry).unwrap();

        let now = chrono::Local::now();
        let local_date = now.format("%Y-%m-%d").to_string();
        let local_hour = now.format("%H").to_string();

        let started_at: String = db
            .conn
            .query_row(
                "SELECT started_at FROM sync_log WHERE command = 'update'",
                [],
                |row| row.get(0),
            )
            .unwrap();

        assert!(
            started_at.starts_with(&local_date),
            "expected started_at '{}' to start with local date '{}'",
            started_at,
            local_date
        );

        let stored_hour = &started_at[11..13];
        let diff = (stored_hour.parse::<i32>().unwrap() - local_hour.parse::<i32>().unwrap()).abs();
        assert!(
            diff <= 1,
            "stored hour '{}' differs too much from local hour '{}'",
            stored_hour,
            local_hour
        );
    }
}
