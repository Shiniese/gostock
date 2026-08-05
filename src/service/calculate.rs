use crate::db::indicators::IndicatorRow;
use crate::db::kline::KlineRow;
use crate::indicators::calculations as calc;
use crate::indicators::helper::shift;

/// Compute all indicators for a chronologically-ordered slice of klines.
/// Returns one IndicatorRow per input kline (same order).
pub fn compute_indicators(klines: &[KlineRow]) -> Vec<IndicatorRow> {
    let n = klines.len();
    if n == 0 {
        return Vec::new();
    }

    let opens: Vec<f64> = klines.iter().map(|k| k.open).collect();
    let closes: Vec<f64> = klines.iter().map(|k| k.close).collect();
    let highs: Vec<f64> = klines.iter().map(|k| k.high).collect();
    let lows: Vec<f64> = klines.iter().map(|k| k.low).collect();
    let volumes: Vec<f64> = klines.iter().map(|k| k.volume).collect();
    let turnovers: Vec<f64> = klines.iter().map(|k| k.turnover).collect();
    let change_pcts: Vec<f64> = klines.iter().map(|k| k.change_pct).collect();

    let prev_closes = shift(&closes, 1, closes[0]);

    let (macd, macds, macdh) = calc::macd_em(&closes);
    let (kdjk, kdjd, kdjj) = calc::stoch(&highs, &lows, &closes);
    let (boll_ub, boll, boll_lb) = calc::boll(&closes);
    let (trix, trix_20_sma) = calc::trix(&closes);
    let tema = calc::tema(&closes);
    let (cr, cr_ma1, cr_ma2, cr_ma3) = calc::cr_em(&closes, &highs, &lows);
    let (rsi, rsi6, rsi12, rsi24) = calc::rsi(&closes);
    let (vr, vr_6_sma) = calc::vr(&closes, &volumes, &change_pcts);
    let (roc, rocma, rocema) = calc::roc_em(&closes);
    let (atr, tr) = calc::atr(&highs, &lows, &closes);
    let (pdi, mdi, dx, adx, adxr) = calc::dmi_em(&highs, &lows, &closes);
    let (wr_6, wr_10, wr_14) = calc::wr_em(&highs, &lows, &closes);
    let (cci, cci_84) = calc::cci(&highs, &lows, &closes);
    let (dma, dma_10_sma) = calc::dma(&closes);
    let (psy, psyma) = calc::psy(&closes, &prev_closes);
    let (br, ar) = calc::brar(&closes, &highs, &lows, &opens, &prev_closes);
    let (emv, emva) = calc::emv(&closes, &highs, &lows, &turnovers);
    let (bias, bias_12, bias_24) = calc::bias(&closes);
    let (mfi, mfisma) = calc::mfi(&highs, &lows, &closes, &volumes);
    let (vwma, mvwma) = calc::vwma(&closes, &volumes, &turnovers);
    let (ppo, ppos, ppoh) = calc::ppo(&closes);
    let (m_price_out, _) = calc::m_price(&turnovers, &volumes);
    let (wt1, wt2) = calc::wt(&closes, &m_price_out);
    let (supertrend_ub, supertrend_lb, supertrend) = calc::supertrend(&highs, &lows, &closes, &atr);
    let (dpo, madpo) = calc::dpo(&closes);
    let vhf = calc::vhf(&closes, &prev_closes);
    let (rvi, rvis) = calc::rvi(&closes, &highs, &lows, &opens, &prev_closes);
    let (obv, obv_ma) = calc::obv_em_calc(&closes, &volumes);
    let sar = calc::sar_em_calc(&highs, &lows, &closes);
    let (expma12, expma50) = calc::expma(&closes);
    let bbi = calc::bbi(&closes);
    let (ma5, ma10, ma20, ma30, ma60, ma200) = calc::ma(&closes);
    let (stochrsi_k, stochrsi_d) = calc::stochrsi(&closes, &rsi);
    let (_fi, force_2, force_13) = calc::fi(&closes, &volumes);
    let (ene_ue, ene, ene_le) = calc::ene(&closes);
    let (vol5, vol10) = calc::vol(&closes, &volumes);

    let mut rows = Vec::with_capacity(n);
    for i in 0..n {
        rows.push(IndicatorRow {
            code: klines[i].code.clone(),
            date: klines[i].date.clone(),
            macd: macd[i],
            macds: macds[i],
            macdh: macdh[i],
            kdjk: kdjk[i],
            kdjd: kdjd[i],
            kdjj: kdjj[i],
            boll_ub: boll_ub[i],
            boll: boll[i],
            boll_lb: boll_lb[i],
            trix: trix[i],
            trix_20_sma: trix_20_sma[i],
            tema: tema[i],
            cr: cr[i],
            cr_ma1: cr_ma1[i],
            cr_ma2: cr_ma2[i],
            cr_ma3: cr_ma3[i],
            rsi: rsi[i],
            rsi6: rsi6[i],
            rsi12: rsi12[i],
            rsi24: rsi24[i],
            vr: vr[i],
            vr_6_sma: vr_6_sma[i],
            roc: roc[i],
            rocma: rocma[i],
            rocema: rocema[i],
            pdi: pdi[i],
            mdi: mdi[i],
            dx: dx[i],
            adx: adx[i],
            adxr: adxr[i],
            wr_6: wr_6[i],
            wr_10: wr_10[i],
            wr_14: wr_14[i],
            cci: cci[i],
            cci_84: cci_84[i],
            tr: tr[i],
            atr: atr[i],
            dma: dma[i],
            dma_10_sma: dma_10_sma[i],
            obv: obv[i],
            obv_ma: obv_ma[i],
            sar: sar[i],
            psy: psy[i],
            psyma: psyma[i],
            br: br[i],
            ar: ar[i],
            emv: emv[i],
            emva: emva[i],
            bias: bias[i],
            bias_12: bias_12[i],
            bias_24: bias_24[i],
            mfi: mfi[i],
            mfisma: mfisma[i],
            vwma: vwma[i],
            mvwma: mvwma[i],
            ppo: ppo[i],
            ppos: ppos[i],
            ppoh: ppoh[i],
            wt1: wt1[i],
            wt2: wt2[i],
            supertrend_ub: supertrend_ub[i],
            supertrend: supertrend[i],
            supertrend_lb: supertrend_lb[i],
            dpo: dpo[i],
            madpo: madpo[i],
            vhf: vhf[i],
            rvi: rvi[i],
            rvis: rvis[i],
            fi: _fi[i],
            force_2: force_2[i],
            force_13: force_13[i],
            ene_ue: ene_ue[i],
            ene: ene[i],
            ene_le: ene_le[i],
            vol5: vol5[i],
            vol10: vol10[i],
            ma5: ma5[i],
            ma10: ma10[i],
            ma20: ma20[i],
            ma30: ma30[i],
            ma60: ma60[i],
            ma200: ma200[i],
            expma12: expma12[i],
            expma50: expma50[i],
            bbi: bbi[i],
            stochrsi_k: stochrsi_k[i],
            stochrsi_d: stochrsi_d[i],
            buy_score: 0,
            sell_score: 0,
            advice: String::new(),
        });
    }
    rows
}

#[cfg(test)]
mod tests {
    use super::*;

    fn make_klines(closes: &[f64]) -> Vec<KlineRow> {
        closes
            .iter()
            .enumerate()
            .map(|(i, &c)| KlineRow {
                code: "000001".to_string(),
                date: format!("2026-01-{:02}", i + 1),
                open: c - 0.2,
                close: c,
                high: c + 0.5,
                low: c - 0.5,
                volume: 100000.0 + i as f64 * 1000.0,
                turnover: (100000.0 + i as f64 * 1000.0) * c,
                change_pct: 1.0,
                amplitude: 1.0,
                change_amt: 0.2,
                turnover_rate: 1.0,
            })
            .collect()
    }

    #[test]
    fn empty_input_returns_empty() {
        let rows = compute_indicators(&[]);
        assert!(rows.is_empty());
    }

    #[test]
    fn output_length_matches_input() {
        let closes: Vec<f64> = (1..=60).map(|i| 10.0 + i as f64 * 0.1).collect();
        let klines = make_klines(&closes);
        let rows = compute_indicators(&klines);
        assert_eq!(rows.len(), klines.len());
    }

    #[test]
    fn preserves_code_and_date() {
        let closes: Vec<f64> = (1..=30).map(|i| 10.0 + i as f64 * 0.1).collect();
        let klines = make_klines(&closes);
        let rows = compute_indicators(&klines);
        assert_eq!(rows[0].code, "000001");
        assert_eq!(rows[0].date, "2026-01-01");
        assert_eq!(rows[29].date, "2026-01-30");
    }

    #[test]
    fn ma20_computed_after_enough_data() {
        let closes: Vec<f64> = (1..=30).map(|i| 10.0 + i as f64 * 0.1).collect();
        let klines = make_klines(&closes);
        let rows = compute_indicators(&klines);
        // MA20 at index 25 should be a sensible average, not zero
        assert!(rows[25].ma20 > 0.0, "ma20 should be computed with enough data");
    }

    #[test]
    fn no_nan_in_output() {
        let closes: Vec<f64> = (1..=60).map(|i| 10.0 + (i as f64 * 0.3).sin()).collect();
        let klines = make_klines(&closes);
        let rows = compute_indicators(&klines);
        for r in &rows {
            assert!(!r.macd.is_nan(), "macd should not be NaN");
            assert!(!r.rsi.is_nan(), "rsi should not be NaN");
            assert!(!r.ma20.is_nan(), "ma20 should not be NaN");
        }
    }
}
