use crate::db::indicators::IndicatorsDao;
use crate::db::kline::{KlineDao, KlineRow, Period};
use crate::db::Database;
use std::io::Write;

/// One row of data for export: kline fields plus optional indicator fields.
pub struct ExportRow {
    pub kline: KlineRow,
    pub indicator: Option<crate::db::indicators::IndicatorRow>,
}

const INDICATOR_COLS: &[&str] = &[
    "macd", "macds", "macdh", "kdjk", "kdjd", "kdjj", "boll_ub", "boll", "boll_lb",
    "trix", "tema", "cr", "rsi", "vr", "roc", "pdi", "mdi", "adx", "wr_14", "cci",
    "atr", "dma", "psy", "br", "ar", "emv", "bias", "mfi", "vwma", "ppo", "wt1", "wt2",
    "supertrend", "dpo", "vhf", "rvi", "ene", "vol5", "vol10",
    "ma5", "ma10", "ma20", "ma30", "ma60", "ma200",
    "expma12", "expma50", "obv", "obv_ma", "sar", "bbi",
    "stochrsi_k", "stochrsi_d",
];

/// Collect export rows for the given codes (or all if empty) within an optional
/// date range, optionally joining indicator data.
pub fn build_export_rows(
    db: &Database,
    codes: &[String],
    period: &Period,
    from: Option<&str>,
    to: Option<&str>,
    include_indicators: bool,
) -> anyhow::Result<Vec<ExportRow>> {
    let kline_dao = KlineDao::new(&db.conn);
    let ind_dao = IndicatorsDao::new(&db.conn);

    let target_codes: Vec<String> = if codes.is_empty() {
        kline_dao.distinct_codes(period)?
    } else {
        codes.to_vec()
    };

    let mut rows = Vec::new();
    for code in &target_codes {
        let klines = kline_dao.get_klines(code, period, from, to)?;
        for k in klines {
            let indicator = if include_indicators {
                ind_dao.get_row(code, &k.date, period)?
            } else {
                None
            };
            rows.push(ExportRow { kline: k, indicator });
        }
    }
    Ok(rows)
}

fn indicator_value(row: &ExportRow, col: &str) -> f64 {
    match &row.indicator {
        Some(ind) => match col {
            "macd" => ind.macd,
            "macds" => ind.macds,
            "macdh" => ind.macdh,
            "kdjk" => ind.kdjk,
            "kdjd" => ind.kdjd,
            "kdjj" => ind.kdjj,
            "boll_ub" => ind.boll_ub,
            "boll" => ind.boll,
            "boll_lb" => ind.boll_lb,
            "trix" => ind.trix,
            "tema" => ind.tema,
            "cr" => ind.cr,
            "rsi" => ind.rsi,
            "vr" => ind.vr,
            "roc" => ind.roc,
            "pdi" => ind.pdi,
            "mdi" => ind.mdi,
            "adx" => ind.adx,
            "wr_14" => ind.wr_14,
            "cci" => ind.cci,
            "atr" => ind.atr,
            "dma" => ind.dma,
            "psy" => ind.psy,
            "br" => ind.br,
            "ar" => ind.ar,
            "emv" => ind.emv,
            "bias" => ind.bias,
            "mfi" => ind.mfi,
            "vwma" => ind.vwma,
            "ppo" => ind.ppo,
            "wt1" => ind.wt1,
            "wt2" => ind.wt2,
            "supertrend" => ind.supertrend,
            "dpo" => ind.dpo,
            "vhf" => ind.vhf,
            "rvi" => ind.rvi,
            "ene" => ind.ene,
            "vol5" => ind.vol5,
            "vol10" => ind.vol10,
            "ma5" => ind.ma5,
            "ma10" => ind.ma10,
            "ma20" => ind.ma20,
            "ma30" => ind.ma30,
            "ma60" => ind.ma60,
            "ma200" => ind.ma200,
            "expma12" => ind.expma12,
            "expma50" => ind.expma50,
            "obv" => ind.obv,
            "obv_ma" => ind.obv_ma,
            "sar" => ind.sar,
            "bbi" => ind.bbi,
            "stochrsi_k" => ind.stochrsi_k,
            "stochrsi_d" => ind.stochrsi_d,
            _ => 0.0,
        },
        None => 0.0,
    }
}

pub fn write_csv<W: Write>(w: &mut W, rows: &[ExportRow], include_indicators: bool) -> anyhow::Result<()> {
    let mut header = vec![
        "code", "date", "open", "close", "high", "low", "volume", "turnover",
        "change_pct", "amplitude", "change_amt", "turnover_rate",
    ];
    if include_indicators {
        header.extend_from_slice(INDICATOR_COLS);
    }
    writeln!(w, "{}", header.join(","))?;

    for r in rows {
        let k = &r.kline;
        let mut line = vec![
            k.code.clone(),
            k.date.clone(),
            fmt(k.open),
            fmt(k.close),
            fmt(k.high),
            fmt(k.low),
            fmt(k.volume),
            fmt(k.turnover),
            fmt(k.change_pct),
            fmt(k.amplitude),
            fmt(k.change_amt),
            fmt(k.turnover_rate),
        ];
        if include_indicators {
            for c in INDICATOR_COLS {
                line.push(fmt(indicator_value(r, c)));
            }
        }
        writeln!(w, "{}", line.join(","))?;
    }
    Ok(())
}

pub fn write_json<W: Write>(w: &mut W, rows: &[ExportRow], include_indicators: bool) -> anyhow::Result<()> {
    let arr: Vec<serde_json::Value> = rows
        .iter()
        .map(|r| {
            let k = &r.kline;
            let mut obj = serde_json::json!({
                "code": k.code,
                "date": k.date,
                "open": k.open,
                "close": k.close,
                "high": k.high,
                "low": k.low,
                "volume": k.volume,
                "turnover": k.turnover,
                "change_pct": k.change_pct,
                "amplitude": k.amplitude,
                "change_amt": k.change_amt,
                "turnover_rate": k.turnover_rate,
            });
            if include_indicators {
                if r.indicator.is_some() {
                    for c in INDICATOR_COLS {
                        obj[c] = serde_json::json!(indicator_value(r, c));
                    }
                }
            }
            obj
        })
        .collect();
    writeln!(w, "{}", serde_json::to_string_pretty(&arr)?)?;
    Ok(())
}

fn fmt(v: f64) -> String {
    if v.is_nan() {
        String::new()
    } else if v.fract() == 0.0 {
        format!("{}", v as i64)
    } else {
        format!("{:.4}", v)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::db::kline::KlineDao;

    fn setup() -> (Database, String) {
        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        let code = "000001".to_string();
        let kline_dao = KlineDao::new(&db.conn);
        let rows = vec![
            KlineRow {
                code: code.clone(),
                date: "2026-01-01".to_string(),
                open: 10.0, close: 10.5, high: 11.0, low: 9.8,
                volume: 1000.0, turnover: 10500.0, change_pct: 1.0,
                amplitude: 2.0, change_amt: 0.1, turnover_rate: 1.0,
            },
            KlineRow {
                code: code.clone(),
                date: "2026-01-02".to_string(),
                open: 10.5, close: 10.8, high: 11.2, low: 10.4,
                volume: 1100.0, turnover: 11880.0, change_pct: 2.0,
                amplitude: 1.5, change_amt: 0.2, turnover_rate: 1.1,
            },
        ];
        kline_dao.bulk_upsert(&Period::Daily, &rows).unwrap();
        (db, code)
    }

    #[test]
    fn builds_rows_for_code() {
        let (db, code) = setup();
        let rows = build_export_rows(&db, &[code], &Period::Daily, None, None, false).unwrap();
        assert_eq!(rows.len(), 2);
        assert_eq!(rows[0].kline.close, 10.5);
    }

    #[test]
    fn csv_output_has_header_and_rows() {
        let (db, code) = setup();
        let rows = build_export_rows(&db, &[code], &Period::Daily, None, None, false).unwrap();
        let mut buf = Vec::new();
        write_csv(&mut buf, &rows, false).unwrap();
        let text = String::from_utf8(buf).unwrap();
        let lines: Vec<&str> = text.lines().collect();
        assert_eq!(lines.len(), 3, "header + 2 data rows");
        assert!(lines[0].starts_with("code,date,open,close"));
        assert!(lines[1].contains("2026-01-01"));
        assert!(lines[1].contains("10.5"));
    }

    #[test]
    fn json_output_is_valid_array() {
        let (db, code) = setup();
        let rows = build_export_rows(&db, &[code], &Period::Daily, None, None, false).unwrap();
        let mut buf = Vec::new();
        write_json(&mut buf, &rows, false).unwrap();
        let v: serde_json::Value = serde_json::from_slice(&buf).unwrap();
        assert!(v.is_array());
        assert_eq!(v.as_array().unwrap().len(), 2);
        assert_eq!(v[0]["close"], 10.5);
    }

    #[test]
    fn date_range_filter() {
        let (db, code) = setup();
        let rows = build_export_rows(&db, &[code], &Period::Daily, Some("2026-01-02"), None, false).unwrap();
        assert_eq!(rows.len(), 1);
        assert_eq!(rows[0].kline.date, "2026-01-02");
    }
}
