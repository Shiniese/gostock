use rusqlite::{params, Connection};
use crate::db::kline::Period;

pub fn indicators_table(period: &Period) -> &'static str {
    match period {
        Period::Daily => "indicators_daily",
        Period::Weekly => "indicators_weekly",
        Period::Monthly => "indicators_monthly",
    }
}

/// A row of computed indicators. Field order matches the schema.
#[derive(Debug, Clone, Default)]
pub struct IndicatorRow {
    pub code: String,
    pub date: String,
    pub macd: f64,
    pub macds: f64,
    pub macdh: f64,
    pub kdjk: f64,
    pub kdjd: f64,
    pub kdjj: f64,
    pub boll_ub: f64,
    pub boll: f64,
    pub boll_lb: f64,
    pub trix: f64,
    pub trix_20_sma: f64,
    pub tema: f64,
    pub cr: f64,
    pub cr_ma1: f64,
    pub cr_ma2: f64,
    pub cr_ma3: f64,
    pub rsi: f64,
    pub rsi6: f64,
    pub rsi12: f64,
    pub rsi24: f64,
    pub vr: f64,
    pub vr_6_sma: f64,
    pub roc: f64,
    pub rocma: f64,
    pub rocema: f64,
    pub pdi: f64,
    pub mdi: f64,
    pub dx: f64,
    pub adx: f64,
    pub adxr: f64,
    pub wr_6: f64,
    pub wr_10: f64,
    pub wr_14: f64,
    pub cci: f64,
    pub cci_84: f64,
    pub tr: f64,
    pub atr: f64,
    pub dma: f64,
    pub dma_10_sma: f64,
    pub obv: f64,
    pub sar: f64,
    pub psy: f64,
    pub psyma: f64,
    pub br: f64,
    pub ar: f64,
    pub emv: f64,
    pub emva: f64,
    pub bias: f64,
    pub bias_12: f64,
    pub bias_24: f64,
    pub mfi: f64,
    pub mfisma: f64,
    pub vwma: f64,
    pub mvwma: f64,
    pub ppo: f64,
    pub ppos: f64,
    pub ppoh: f64,
    pub wt1: f64,
    pub wt2: f64,
    pub supertrend_ub: f64,
    pub supertrend: f64,
    pub supertrend_lb: f64,
    pub dpo: f64,
    pub madpo: f64,
    pub vhf: f64,
    pub rvi: f64,
    pub rvis: f64,
    pub fi: f64,
    pub force_2: f64,
    pub force_13: f64,
    pub ene_ue: f64,
    pub ene: f64,
    pub ene_le: f64,
    pub vol5: f64,
    pub vol10: f64,
    pub ma20: f64,
    pub ma200: f64,
    pub ma5: f64,
    pub ma10: f64,
    pub ma30: f64,
    pub ma60: f64,
    pub expma12: f64,
    pub expma50: f64,
    pub obv_ma: f64,
    pub bbi: f64,
    pub stochrsi_k: f64,
    pub stochrsi_d: f64,
    pub buy_score: i64,
    pub sell_score: i64,
    pub advice: String,
}

const COLUMNS: &str = "code, date, macd, macds, macdh, kdjk, kdjd, kdjj, boll_ub, boll, boll_lb, \
trix, trix_20_sma, tema, cr, cr_ma1, cr_ma2, cr_ma3, rsi, rsi6, rsi12, rsi24, vr, vr_6_sma, \
roc, rocma, rocema, pdi, mdi, dx, adx, adxr, wr_6, wr_10, wr_14, cci, cci_84, tr, atr, dma, \
dma_10_sma, obv, sar, psy, psyma, br, ar, emv, emva, bias, bias_12, bias_24, mfi, mfisma, \
vwma, mvwma, ppo, ppos, ppoh, wt1, wt2, supertrend_ub, supertrend, supertrend_lb, dpo, madpo, \
vhf, rvi, rvis, fi, force_2, force_13, ene_ue, ene, ene_le, vol5, vol10, ma20, ma200, \
ma5, ma10, ma30, ma60, expma12, expma50, obv_ma, bbi, stochrsi_k, stochrsi_d, \
buy_score, sell_score, advice";

pub struct IndicatorsDao<'a> {
    conn: &'a Connection,
}

/// Read a full IndicatorRow from a row whose columns are in schema order
/// (code, date, then the 82 indicator fields in declaration order).
///
/// SQLite has no NaN representation, so NaN values written by the indicator
/// calculations are stored as NULL; we read them back as 0.0 to match the
/// `clean_nan` convention used everywhere else.
fn read_indicator_row(row: &rusqlite::Row) -> rusqlite::Result<IndicatorRow> {
    let f = |i: usize| -> f64 {
        match row.get::<usize, Option<f64>>(i) {
            Ok(Some(v)) => v,
            _ => 0.0,
        }
    };
    Ok(IndicatorRow {
        code: row.get(0)?,
        date: row.get(1)?,
        macd: f(2),
        macds: f(3),
        macdh: f(4),
        kdjk: f(5),
        kdjd: f(6),
        kdjj: f(7),
        boll_ub: f(8),
        boll: f(9),
        boll_lb: f(10),
        trix: f(11),
        trix_20_sma: f(12),
        tema: f(13),
        cr: f(14),
        cr_ma1: f(15),
        cr_ma2: f(16),
        cr_ma3: f(17),
        rsi: f(18),
        rsi6: f(19),
        rsi12: f(20),
        rsi24: f(21),
        vr: f(22),
        vr_6_sma: f(23),
        roc: f(24),
        rocma: f(25),
        rocema: f(26),
        pdi: f(27),
        mdi: f(28),
        dx: f(29),
        adx: f(30),
        adxr: f(31),
        wr_6: f(32),
        wr_10: f(33),
        wr_14: f(34),
        cci: f(35),
        cci_84: f(36),
        tr: f(37),
        atr: f(38),
        dma: f(39),
        dma_10_sma: f(40),
        obv: f(41),
        sar: f(42),
        psy: f(43),
        psyma: f(44),
        br: f(45),
        ar: f(46),
        emv: f(47),
        emva: f(48),
        bias: f(49),
        bias_12: f(50),
        bias_24: f(51),
        mfi: f(52),
        mfisma: f(53),
        vwma: f(54),
        mvwma: f(55),
        ppo: f(56),
        ppos: f(57),
        ppoh: f(58),
        wt1: f(59),
        wt2: f(60),
        supertrend_ub: f(61),
        supertrend: f(62),
        supertrend_lb: f(63),
        dpo: f(64),
        madpo: f(65),
        vhf: f(66),
        rvi: f(67),
        rvis: f(68),
        fi: f(69),
        force_2: f(70),
        force_13: f(71),
        ene_ue: f(72),
        ene: f(73),
        ene_le: f(74),
        vol5: f(75),
        vol10: f(76),
        ma20: f(77),
        ma200: f(78),
        ma5: f(79),
        ma10: f(80),
        ma30: f(81),
        ma60: f(82),
        expma12: f(83),
        expma50: f(84),
        obv_ma: f(85),
        bbi: f(86),
        stochrsi_k: f(87),
        stochrsi_d: f(88),
        buy_score: row.get(89)?,
        sell_score: row.get(90)?,
        advice: row.get(91)?,
    })
}

impl<'a> IndicatorsDao<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    /// Fetch a single indicator row by code + date.
    pub fn get_row(&self, code: &str, date: &str, period: &Period) -> anyhow::Result<Option<IndicatorRow>> {
        let table = indicators_table(period);
        let mut stmt = self
            .conn
            .prepare(&format!("SELECT * FROM {} WHERE code = ?1 AND date = ?2", table))?;
        let mut rows = stmt.query_map(params![code, date], |row| read_indicator_row(row))?;
        match rows.next() {
            Some(r) => Ok(Some(r?)),
            None => Ok(None),
        }
    }

    /// Fetch the latest indicator row and its predecessor (for cross detection).
    /// Returns (current, previous). `previous` is None for the first row.
    pub fn get_latest_with_prev(&self, code: &str, period: &Period) -> anyhow::Result<(Option<IndicatorRow>, Option<IndicatorRow>)> {
        let table = indicators_table(period);
        let mut stmt = self.conn.prepare(&format!(
            "SELECT * FROM {} WHERE code = ?1 ORDER BY date DESC LIMIT 2",
            table
        ))?;
        let rows = stmt.query_map(params![code], |row| read_indicator_row(row))?;
        let mut collected: Vec<IndicatorRow> = Vec::new();
        for r in rows {
            collected.push(r?);
        }
        collected.sort_by(|a, b| a.date.cmp(&b.date));
        match collected.len() {
            0 => Ok((None, None)),
            1 => Ok((Some(collected[0].clone()), None)),
            _ => Ok((Some(collected[1].clone()), Some(collected[0].clone()))),
        }
    }

    /// All distinct stock codes present in the indicator table.
    pub fn distinct_codes(&self, period: &Period) -> anyhow::Result<Vec<String>> {
        let table = indicators_table(period);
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

    pub fn bulk_upsert(&self, period: &Period, rows: &[IndicatorRow]) -> anyhow::Result<usize> {
        let table = indicators_table(period);
        // 92 columns total; build placeholders ?1..?92
        let placeholders: Vec<String> = (1..=92).map(|i| format!("?{}", i)).collect();
        let sql = format!(
            "INSERT OR REPLACE INTO {} ({}) VALUES ({})",
            table,
            COLUMNS,
            placeholders.join(", ")
        );

        let tx = self.conn.unchecked_transaction()?;
        let mut count = 0;
        {
            let mut stmt = tx.prepare(&sql)?;
            for r in rows {
                stmt.execute(params![
                    r.code, r.date, r.macd, r.macds, r.macdh, r.kdjk, r.kdjd, r.kdjj,
                    r.boll_ub, r.boll, r.boll_lb, r.trix, r.trix_20_sma, r.tema, r.cr,
                    r.cr_ma1, r.cr_ma2, r.cr_ma3, r.rsi, r.rsi6, r.rsi12, r.rsi24, r.vr,
                    r.vr_6_sma, r.roc, r.rocma, r.rocema, r.pdi, r.mdi, r.dx, r.adx, r.adxr,
                    r.wr_6, r.wr_10, r.wr_14, r.cci, r.cci_84, r.tr, r.atr, r.dma,
                    r.dma_10_sma, r.obv, r.sar, r.psy, r.psyma, r.br, r.ar, r.emv, r.emva,
                    r.bias, r.bias_12, r.bias_24, r.mfi, r.mfisma, r.vwma, r.mvwma, r.ppo,
                    r.ppos, r.ppoh, r.wt1, r.wt2, r.supertrend_ub, r.supertrend,
                    r.supertrend_lb, r.dpo, r.madpo, r.vhf, r.rvi, r.rvis, r.fi, r.force_2,
                    r.force_13, r.ene_ue, r.ene, r.ene_le, r.vol5, r.vol10, r.ma20, r.ma200,
                    r.ma5, r.ma10, r.ma30, r.ma60, r.expma12, r.expma50, r.obv_ma, r.bbi,
                    r.stochrsi_k, r.stochrsi_d, r.buy_score, r.sell_score, r.advice,
                ])?;
                count += 1;
            }
        }
        tx.commit()?;
        Ok(count)
    }

    pub fn count(&self, period: &Period, code: Option<&str>) -> anyhow::Result<i64> {
        let table = indicators_table(period);
        let count: i64 = match code {
            Some(c) => self.conn.query_row(
                &format!("SELECT COUNT(*) FROM {} WHERE code = ?1", table),
                params![c],
                |row| row.get(0),
            )?,
            None => self
                .conn
                .query_row(&format!("SELECT COUNT(*) FROM {}", table), [], |row| {
                    row.get(0)
                })?,
        };
        Ok(count)
    }

    pub fn get_latest_date(&self, code: &str, period: &Period) -> anyhow::Result<Option<String>> {
        let table = indicators_table(period);
        let result: Option<String> = self.conn.query_row(
            &format!("SELECT MAX(date) FROM {} WHERE code = ?1", table),
            params![code],
            |row| row.get(0),
        )?;
        Ok(result)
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

    fn sample_row(code: &str, date: &str, macd: f64) -> IndicatorRow {
        IndicatorRow {
            code: code.to_string(),
            date: date.to_string(),
            macd,
            rsi: 50.0,
            ma20: 10.0,
            buy_score: 3,
            sell_score: 1,
            advice: "买入".to_string(),
            ..Default::default()
        }
    }

    #[test]
    fn bulk_upsert_and_count() {
        let db = setup_db();
        let dao = IndicatorsDao::new(&db.conn);
        let period = Period::Daily;

        let rows = vec![
            sample_row("000001", "2026-01-05", 0.1),
            sample_row("000001", "2026-01-06", 0.2),
        ];
        let count = dao.bulk_upsert(&period, &rows).unwrap();
        assert_eq!(count, 2);
        assert_eq!(dao.count(&period, Some("000001")).unwrap(), 2);
    }

    #[test]
    fn upsert_replaces_existing() {
        let db = setup_db();
        let dao = IndicatorsDao::new(&db.conn);
        let period = Period::Daily;

        dao.bulk_upsert(&period, &[sample_row("000001", "2026-01-05", 0.1)])
            .unwrap();
        dao.bulk_upsert(&period, &[sample_row("000001", "2026-01-05", 0.9)])
            .unwrap();
        assert_eq!(dao.count(&period, Some("000001")).unwrap(), 1);

        let macd: f64 = db
            .conn
            .query_row(
                "SELECT macd FROM indicators_daily WHERE code='000001' AND date='2026-01-05'",
                [],
                |row| row.get(0),
            )
            .unwrap();
        assert!((macd - 0.9).abs() < f64::EPSILON);
    }

    #[test]
    fn get_latest_date() {
        let db = setup_db();
        let dao = IndicatorsDao::new(&db.conn);
        let period = Period::Daily;

        assert_eq!(dao.get_latest_date("000001", &period).unwrap(), None);

        dao.bulk_upsert(
            &period,
            &[
                sample_row("000001", "2026-01-05", 0.1),
                sample_row("000001", "2026-01-08", 0.2),
            ],
        )
        .unwrap();
        assert_eq!(
            dao.get_latest_date("000001", &period).unwrap(),
            Some("2026-01-08".to_string())
        );
    }

    #[test]
    fn preserves_text_and_score_fields() {
        let db = setup_db();
        let dao = IndicatorsDao::new(&db.conn);
        let period = Period::Daily;

        dao.bulk_upsert(&period, &[sample_row("000001", "2026-01-05", 0.1)])
            .unwrap();

        let (buy, sell, advice): (i64, i64, String) = db
            .conn
            .query_row(
                "SELECT buy_score, sell_score, advice FROM indicators_daily WHERE code='000001'",
                [],
                |row| Ok((row.get(0)?, row.get(1)?, row.get(2)?)),
            )
            .unwrap();
        assert_eq!(buy, 3);
        assert_eq!(sell, 1);
        assert_eq!(advice, "买入");
    }
}
