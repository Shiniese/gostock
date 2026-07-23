use crate::db::indicators::IndicatorRow;
use crate::db::kline::KlineRow;

/// A candidate for screening: latest indicator + kline data, plus the previous
/// indicator row (needed for cross detection).
#[derive(Debug, Clone)]
pub struct ScreenCandidate {
    pub code: String,
    pub date: String,
    pub ind: IndicatorRow,
    pub prev_ind: Option<IndicatorRow>,
    pub kline: KlineRow,
}

/// All screening conditions. Every set condition must hold (logical AND).
#[derive(Debug, Clone, Default)]
pub struct ScreenFilter {
    pub rsi_below: Option<f64>,
    pub rsi_above: Option<f64>,
    pub macd_golden_cross: bool,
    pub macd_death_cross: bool,
    pub macdh_above: Option<f64>,
    pub macdh_below: Option<f64>,
    pub boll_touch_ub: bool,
    pub boll_touch_lb: bool,
    pub kdj_golden_cross: bool,
    pub kdj_death_cross: bool,
    pub cci_cross_above: Option<f64>,
    pub cci_cross_below: Option<f64>,
    pub close_above_ma20: bool,
    pub close_below_ma20: bool,
    pub volume_ratio_above: Option<f64>,
    pub change_pct_above: Option<f64>,
    pub change_pct_below: Option<f64>,
}

impl ScreenFilter {
    pub fn matches(&self, cand: &ScreenCandidate) -> bool {
        let cur = &cand.ind;
        let prev = cand.prev_ind.as_ref();
        let close = cand.kline.close;
        let vol = cand.kline.volume;

        if let Some(v) = self.rsi_below {
            if !(cur.rsi < v) {
                return false;
            }
        }
        if let Some(v) = self.rsi_above {
            if !(cur.rsi > v) {
                return false;
            }
        }
        if self.macd_golden_cross {
            match prev {
                Some(p) if p.macd <= p.macds && cur.macd > cur.macds => {}
                _ => return false,
            }
        }
        if self.macd_death_cross {
            match prev {
                Some(p) if p.macd >= p.macds && cur.macd < cur.macds => {}
                _ => return false,
            }
        }
        if let Some(v) = self.macdh_above {
            if !(cur.macdh > v) {
                return false;
            }
        }
        if let Some(v) = self.macdh_below {
            if !(cur.macdh < v) {
                return false;
            }
        }
        if self.boll_touch_ub {
            if !(close >= cur.boll_ub) {
                return false;
            }
        }
        if self.boll_touch_lb {
            if !(close <= cur.boll_lb) {
                return false;
            }
        }
        if self.kdj_golden_cross {
            match prev {
                Some(p) if p.kdjk <= p.kdjd && cur.kdjk > cur.kdjd => {}
                _ => return false,
            }
        }
        if self.kdj_death_cross {
            match prev {
                Some(p) if p.kdjk >= p.kdjd && cur.kdjk < cur.kdjd => {}
                _ => return false,
            }
        }
        if let Some(th) = self.cci_cross_above {
            match prev {
                Some(p) if p.cci <= th && cur.cci > th => {}
                _ => return false,
            }
        }
        if let Some(th) = self.cci_cross_below {
            match prev {
                Some(p) if p.cci >= th && cur.cci < th => {}
                _ => return false,
            }
        }
        if self.close_above_ma20 {
            if !(close > cur.ma20) {
                return false;
            }
        }
        if self.close_below_ma20 {
            if !(close < cur.ma20) {
                return false;
            }
        }
        if let Some(r) = self.volume_ratio_above {
            if !(cur.vol5 > 0.0 && vol > cur.vol5 * r) {
                return false;
            }
        }
        if let Some(v) = self.change_pct_above {
            if !(cand.kline.change_pct > v) {
                return false;
            }
        }
        if let Some(v) = self.change_pct_below {
            if !(cand.kline.change_pct < v) {
                return false;
            }
        }
        true
    }
}

/// Run a filter over a set of candidates and return the matching ones (in order).
pub fn screen(candidates: &[ScreenCandidate], filter: &ScreenFilter) -> Vec<ScreenCandidate> {
    candidates.iter().filter(|c| filter.matches(c)).cloned().collect()
}

/// Build screening candidates (latest indicator + kline, with previous indicator)
/// for every stock that has indicator data at the given period.
pub fn collect_candidates(db: &crate::db::Database, period: &crate::db::kline::Period) -> anyhow::Result<Vec<ScreenCandidate>> {
    use crate::db::indicators::IndicatorsDao;
    use crate::db::kline::KlineDao;

    let ind_dao = IndicatorsDao::new(&db.conn);
    let kline_dao = KlineDao::new(&db.conn);

    let codes = ind_dao.distinct_codes(period)?;
    let mut candidates = Vec::new();
    for code in &codes {
        let (cur, prev) = ind_dao.get_latest_with_prev(code, period)?;
        let cur = match cur {
            Some(c) => c,
            None => continue,
        };
        let klines = kline_dao.get_klines(code, period, None, None)?;
        let kline = match klines.last() {
            Some(k) => k.clone(),
            None => continue,
        };
        candidates.push(ScreenCandidate {
            code: code.clone(),
            date: cur.date.clone(),
            ind: cur,
            prev_ind: prev,
            kline,
        });
    }
    Ok(candidates)
}

/// Parse CLI filter strings (e.g. "rsi_below=30", "macd_golden_cross") into a
/// ScreenFilter. Unknown keys are ignored (with a warning printed to stderr).
pub fn parse_filters(specs: &[String]) -> ScreenFilter {
    let mut f = ScreenFilter::default();
    for spec in specs {
        let (key, val) = match spec.split_once('=') {
            Some((k, v)) => (k.trim(), Some(v.trim())),
            None => (spec.trim(), None),
        };
        let set_bool = |b: &mut bool| *b = true;
        match key {
            "rsi_below" => f.rsi_below = val.and_then(|v| v.parse().ok()),
            "rsi_above" => f.rsi_above = val.and_then(|v| v.parse().ok()),
            "macd_golden_cross" => set_bool(&mut f.macd_golden_cross),
            "macd_death_cross" => set_bool(&mut f.macd_death_cross),
            "macdh_above" => f.macdh_above = val.and_then(|v| v.parse().ok()),
            "macdh_below" => f.macdh_below = val.and_then(|v| v.parse().ok()),
            "boll_touch_ub" => set_bool(&mut f.boll_touch_ub),
            "boll_touch_lb" => set_bool(&mut f.boll_touch_lb),
            "kdj_golden_cross" => set_bool(&mut f.kdj_golden_cross),
            "kdj_death_cross" => set_bool(&mut f.kdj_death_cross),
            "cci_cross_above" => f.cci_cross_above = val.and_then(|v| v.parse().ok()),
            "cci_cross_below" => f.cci_cross_below = val.and_then(|v| v.parse().ok()),
            "close_above_ma20" => set_bool(&mut f.close_above_ma20),
            "close_below_ma20" => set_bool(&mut f.close_below_ma20),
            "volume_ratio_above" => f.volume_ratio_above = val.and_then(|v| v.parse().ok()),
            "change_pct_above" => f.change_pct_above = val.and_then(|v| v.parse().ok()),
            "change_pct_below" => f.change_pct_below = val.and_then(|v| v.parse().ok()),
            other => eprintln!("Warning: unknown filter '{}' ignored", other),
        }
    }
    f
}

#[cfg(test)]
mod tests {
    use super::*;

    fn cand(macd: f64, macds: f64, rsi: f64, close: f64, vol5: f64, vol: f64, kdjk: f64, kdjd: f64, cci: f64, ma20: f64, boll_ub: f64, boll_lb: f64) -> ScreenCandidate {
        ScreenCandidate {
            code: "000001".to_string(),
            date: "2026-01-02".to_string(),
            ind: IndicatorRow {
                macd, macds, rsi, ma20, vol5, boll_ub, boll_lb, kdjk, kdjd, cci,
                ..Default::default()
            },
            prev_ind: None,
            kline: KlineRow {
                code: "000001".to_string(),
                date: "2026-01-02".to_string(),
                open: close, close, high: close, low: close,
                volume: vol, turnover: 0.0, change_pct: 1.0, amplitude: 1.0,
                change_amt: 0.0, turnover_rate: 0.0,
            },
        }
    }

    fn with_prev(mut c: ScreenCandidate, p_macd: f64, p_macds: f64, p_kdjk: f64, p_kdjd: f64, p_cci: f64) -> ScreenCandidate {
        c.prev_ind = Some(IndicatorRow {
            macd: p_macd, macds: p_macds, kdjk: p_kdjk, kdjd: p_kdjd, cci: p_cci,
            ..Default::default()
        });
        c
    }

    #[test]
    fn empty_filter_matches_all() {
        let cands = vec![cand(0.0, 0.0, 50.0, 10.0, 1.0, 1.0, 50.0, 50.0, 0.0, 10.0, 11.0, 9.0)];
        let f = ScreenFilter::default();
        assert_eq!(screen(&cands, &f).len(), 1);
    }

    #[test]
    fn rsi_below_filter() {
        let c = cand(0.0, 0.0, 30.0, 10.0, 1.0, 1.0, 50.0, 50.0, 0.0, 10.0, 11.0, 9.0);
        let mut f = ScreenFilter::default();
        f.rsi_below = Some(35.0);
        assert!(screen(&[c.clone()], &f).len() == 1);
        f.rsi_below = Some(25.0);
        assert!(screen(&[c], &f).is_empty());
    }

    #[test]
    fn macd_golden_cross_requires_prev() {
        let c = cand(0.5, 0.3, 50.0, 10.0, 1.0, 1.0, 50.0, 50.0, 0.0, 10.0, 11.0, 9.0);
        let mut f = ScreenFilter::default();
        f.macd_golden_cross = true;
        // No prev_ind => cannot detect cross => no match
        assert!(screen(&[c.clone()], &f).is_empty());
        // prev below signal, current above => match
        let c2 = with_prev(c, -0.1, 0.0, 50.0, 50.0, 0.0);
        assert!(screen(&[c2], &f).len() == 1);
    }

    #[test]
    fn kdj_golden_cross() {
        let c = cand(0.0, 0.0, 50.0, 10.0, 1.0, 1.0, 55.0, 50.0, 0.0, 10.0, 11.0, 9.0);
        let mut f = ScreenFilter::default();
        f.kdj_golden_cross = true;
        // prev kdjk <= kdjd, current kdjk > kdjd
        let c2 = with_prev(c.clone(), 0.0, 0.0, 40.0, 50.0, 0.0);
        assert!(screen(&[c2], &f).len() == 1);
        // prev already above => not a cross
        let c3 = with_prev(c, 0.0, 0.0, 60.0, 50.0, 0.0);
        assert!(screen(&[c3], &f).is_empty());
    }

    #[test]
    fn cci_cross_above() {
        let c = cand(0.0, 0.0, 50.0, 10.0, 1.0, 1.0, 50.0, 50.0, 110.0, 10.0, 11.0, 9.0);
        let mut f = ScreenFilter::default();
        f.cci_cross_above = Some(100.0);
        let c2 = with_prev(c.clone(), 0.0, 0.0, 50.0, 50.0, 90.0);
        assert!(screen(&[c2], &f).len() == 1);
        let c3 = with_prev(c, 0.0, 0.0, 50.0, 50.0, 120.0);
        assert!(screen(&[c3], &f).is_empty());
    }

    #[test]
    fn close_above_ma20_and_volume_ratio() {
        let c = cand(0.0, 0.0, 50.0, 12.0, 10.0, 30.0, 50.0, 50.0, 0.0, 10.0, 13.0, 9.0);
        let mut f = ScreenFilter::default();
        f.close_above_ma20 = true;
        assert!(screen(&[c.clone()], &f).len() == 1);
        f.close_above_ma20 = false;
        f.volume_ratio_above = Some(2.0); // vol 30 > vol5 10 * 2 = 20
        assert!(screen(&[c.clone()], &f).len() == 1);
        f.volume_ratio_above = Some(4.0); // 30 < 40
        assert!(screen(&[c], &f).is_empty());
    }

    #[test]
    fn multiple_conditions_and() {
        let c = cand(0.5, 0.3, 30.0, 12.0, 10.0, 30.0, 55.0, 50.0, 110.0, 10.0, 13.0, 9.0);
        let c = with_prev(c, -0.1, 0.0, 40.0, 50.0, 90.0);
        let mut f = ScreenFilter::default();
        f.rsi_below = Some(35.0);
        f.macd_golden_cross = true;
        f.kdj_golden_cross = true;
        f.cci_cross_above = Some(100.0);
        f.close_above_ma20 = true;
        f.volume_ratio_above = Some(2.0);
        assert!(screen(&[c.clone()], &f).len() == 1);
        // break one condition
        f.rsi_below = Some(25.0);
        assert!(screen(&[c], &f).is_empty());
    }

    #[test]
    fn parse_single_key_value() {
        let f = parse_filters(&["rsi_below=30".to_string()]);
        assert_eq!(f.rsi_below, Some(30.0));
    }

    #[test]
    fn parse_bool_flag() {
        let f = parse_filters(&["macd_golden_cross".to_string()]);
        assert!(f.macd_golden_cross);
    }

    #[test]
    fn parse_multiple_and_ignores_unknown() {
        let specs = vec![
            "rsi_below=35".to_string(),
            "close_above_ma20".to_string(),
            "volume_ratio_above=2.5".to_string(),
            "bogus_filter".to_string(),
        ];
        let f = parse_filters(&specs);
        assert_eq!(f.rsi_below, Some(35.0));
        assert!(f.close_above_ma20);
        assert_eq!(f.volume_ratio_above, Some(2.5));
    }

    #[test]
    fn end_to_end_pipeline_offline() {
        use crate::db::indicators::IndicatorsDao;
        use crate::db::kline::{KlineDao, Period};
        use crate::db::Database;
        use crate::service::calculate::compute_indicators;

        let db = Database::open_in_memory().unwrap();
        db.init_schema().unwrap();
        let kline_dao = KlineDao::new(&db.conn);
        let ind_dao = IndicatorsDao::new(&db.conn);

        // Build 30 days of synthetic klines for two stocks.
        let mut make = |code: &str, base: f64| -> Vec<KlineRow> {
            (0..30)
                .map(|i| {
                    let close = base + (i as f64) * 0.1;
                    KlineRow {
                        code: code.to_string(),
                        date: format!("2026-01-{:02}", i + 1),
                        open: close - 0.1,
                        close,
                        high: close + 0.2,
                        low: close - 0.2,
                        volume: 1000.0 + i as f64 * 50.0,
                        turnover: (1000.0 + i as f64 * 50.0) * close,
                        change_pct: 1.0,
                        amplitude: 1.0,
                        change_amt: 0.1,
                        turnover_rate: 1.0,
                    }
                })
                .collect()
        };

        let klines_a = make("000001", 10.0);
        let klines_b = make("000002", 20.0);
        kline_dao.bulk_upsert(&Period::Daily, &klines_a).unwrap();
        kline_dao.bulk_upsert(&Period::Daily, &klines_b).unwrap();

        // Compute + store indicators.
        let rows_a = compute_indicators(&klines_a);
        let rows_b = compute_indicators(&klines_b);
        ind_dao.bulk_upsert(&Period::Daily, &rows_a).unwrap();
        ind_dao.bulk_upsert(&Period::Daily, &rows_b).unwrap();

        // Collect candidates and screen for "close above ma20".
        let candidates = collect_candidates(&db, &Period::Daily).unwrap();
        assert_eq!(candidates.len(), 2);

        let mut filter = ScreenFilter::default();
        filter.close_above_ma20 = true;
        let matched = screen(&candidates, &filter);
        assert_eq!(matched.len(), 2, "both stocks close above their ma20");

        // A stricter filter should exclude at least one.
        let mut strict = ScreenFilter::default();
        strict.rsi_below = Some(10.0);
        let matched_strict = screen(&candidates, &strict);
        assert!(matched_strict.len() < 2);
    }
}
