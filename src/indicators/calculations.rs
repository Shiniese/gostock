use kand::ohlcv::{
    atr, bbands, cci, ema, macd, mfi, obv, roc, rsi, sar, sma, tema, trange, trix, willr,
};

use super::helper::*;

// ================= 指标计算函数 =================

pub fn macd(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let len = closes.len();
    let mut macd_out = vec![f64::NAN; len];
    let mut macds_out = vec![f64::NAN; len];
    let mut macdh_out = vec![f64::NAN; len];

    // 新增两个缓冲区用于接收 fast_ema 和 slow_ema
    let mut fast_ema_out = vec![f64::NAN; len];
    let mut slow_ema_out = vec![f64::NAN; len];

    // 传入所有 9 个参数
    let _ = macd::macd(
        closes,
        12,
        26,
        9,
        &mut macd_out,
        &mut macds_out,
        &mut macdh_out,
        &mut fast_ema_out,
        &mut slow_ema_out,
    );

    clean_nan(&mut macd_out);
    clean_nan(&mut macds_out);
    clean_nan(&mut macdh_out);
    clean_inf(&mut macd_out);
    clean_inf(&mut macds_out);
    clean_inf(&mut macdh_out);

    (macd_out, macds_out, macdh_out)
}

/// Macd - 东方财富版本
pub fn macd_em(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let (macd_out, macds_out, mut macdh_out) = macd(closes);
    for v in macdh_out.iter_mut() {
        *v *= 2.0;
    }
    (macd_out, macds_out, macdh_out)
}

pub fn stoch(highs: &[f64], lows: &[f64], closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let len = highs.len();
    let k_period = 9usize;

    // RSV = (Close - LowestLow_N) / (HighestHigh_N - LowestLow_N) * 100
    let mut rsv = vec![f64::NAN; len];
    for i in (k_period - 1)..len {
        let mut highest_high = highs[i];
        let mut lowest_low = lows[i];
        for j in 0..k_period {
            let idx = i - j;
            highest_high = highest_high.max(highs[idx]);
            lowest_low = lowest_low.min(lows[idx]);
        }
        let range = highest_high - lowest_low;
        rsv[i] = if range > 0.0 {
            100.0 * (closes[i] - lowest_low) / range
        } else {
            50.0
        };
    }

    // K = SMA(RSV, 3, 1) — Chinese weighted moving average
    // SMA[i] = (input[i] * M + SMA[i-1] * (N - M)) / N
    let mut kdjk = vec![f64::NAN; len];
    for i in 0..len {
        if !rsv[i].is_finite() {
            continue;
        }
        if i == 0 || !kdjk[i - 1].is_finite() {
            kdjk[i] = rsv[i];
        } else {
            kdjk[i] = (rsv[i] + kdjk[i - 1] * 2.0) / 3.0;
        }
    }

    // D = SMA(K, 3, 1)
    let mut kdjd = vec![f64::NAN; len];
    for i in 0..len {
        if !kdjk[i].is_finite() {
            continue;
        }
        if i == 0 || !kdjd[i - 1].is_finite() {
            kdjd[i] = kdjk[i];
        } else {
            kdjd[i] = (kdjk[i] + kdjd[i - 1] * 2.0) / 3.0;
        }
    }

    let mut kdjj = vec![0.0; len];
    for i in 0..len {
        kdjj[i] = 3.0 * kdjk[i] - 2.0 * kdjd[i];
    }

    clean_nan(&mut kdjk);
    clean_nan(&mut kdjd);
    clean_nan(&mut kdjj);

    (kdjk, kdjd, kdjj)
}

/// Simple moving average that tolerates leading NaN values: an output index is
/// only computed when every value in its window is finite. Avoids the NaN
/// propagation that kand's `sma` exhibits when fed an array with leading NaNs.
fn sma_nan_safe(input: &[f64], period: usize) -> Vec<f64> {
    let len = input.len();
    let mut out = vec![f64::NAN; len];
    if period == 0 || len < period {
        return out;
    }
    for i in (period - 1)..len {
        let mut sum = 0.0;
        let mut ok = true;
        for j in 0..period {
            let v = input[i - j];
            if !v.is_finite() {
                ok = false;
                break;
            }
            sum += v;
        }
        if ok {
            out[i] = sum / period as f64;
        }
    }
    out
}

pub fn boll(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let len = closes.len();
    let mut boll_ub = vec![f64::NAN; len];
    let mut boll_mid = vec![f64::NAN; len];
    let mut boll_lb = vec![f64::NAN; len];

    // 新增缺失的输出缓冲区
    let mut output_sma = vec![f64::NAN; len];
    let mut output_var = vec![f64::NAN; len];
    let mut output_sum = vec![f64::NAN; len];
    let mut output_sum_sq = vec![f64::NAN; len];

    // 修正参数列表以匹配 kand::ohlcv::bbands 的签名
    let _ = bbands::bbands(
        closes,
        20,
        2.0,
        2.0,
        &mut boll_ub,
        &mut boll_mid,
        &mut boll_lb,
        &mut output_sma,    // 新增
        &mut output_var,    // 新增
        &mut output_sum,    // 新增
        &mut output_sum_sq, // 新增
    );

    clean_nan(&mut boll_ub);
    clean_nan(&mut boll_mid);
    clean_nan(&mut boll_lb);

    (boll_ub, boll_mid, boll_lb)
}

pub fn trix(closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let len = closes.len();
    let mut trix_out = vec![f64::NAN; len];

    // 新增三个缓冲区用于接收中间 EMA 结果
    let mut ema1_out = vec![f64::NAN; len];
    let mut ema2_out = vec![f64::NAN; len];
    let mut ema3_out = vec![f64::NAN; len];

    // 传入所有 6 个参数以匹配 kand::ohlcv::trix 的签名
    let _ = trix::trix(
        closes,
        12,
        &mut trix_out,
        &mut ema1_out,
        &mut ema2_out,
        &mut ema3_out,
    );

    let mut trix20_sma = vec![f64::NAN; len];
    let _ = sma::sma(&trix_out, 20, &mut trix20_sma);

    clean_nan(&mut trix_out);
    clean_nan(&mut trix20_sma);

    (trix_out, trix20_sma)
}

/// mPrice 计算基于成交额和成交量的均价序列
pub fn m_price(turnovers: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let len = turnovers.len();
    let mut m_price_out = vec![0.0; len];
    for i in 0..len {
        if volumes[i] != 0.0 {
            m_price_out[i] = turnovers[i] / volumes[i];
        }
    }
    let m_price_sf1 = shift(&m_price_out, 1, 0.0);
    (m_price_out, m_price_sf1)
}

pub fn cr(closes: &[f64], highs: &[f64], lows: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut m_price = vec![0.0; n];
    for i in 0..n {
        m_price[i] = (highs[i] + lows[i]) / 2.0;
    }

    let m_price_sf1 = shift(&m_price, 1, m_price[0]);

    let mut h_m = vec![0.0; n];
    let mut m_l = vec![0.0; n];
    for i in 0..n {
        h_m[i] = highs[i] - m_price_sf1[i].min(highs[i]);
        m_l[i] = m_price_sf1[i] - m_price_sf1[i].min(lows[i]);
    }

    let hm_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&h_m, 26, &mut v);
        v
    };
    let ml_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&m_l, 26, &mut v);
        v
    };

    let mut cr_out = vec![0.0; n];
    for i in 0..n {
        let hm_sum = if hm_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            hm_sum_sma[i] * 26.0
        };
        let ml_sum = if ml_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            ml_sum_sma[i] * 26.0
        };

        if ml_sum != 0.0 && !ml_sum.is_nan() {
            cr_out[i] = hm_sum / ml_sum * 100.0;
        }
    }

    clean_nan(&mut cr_out);
    clean_inf(&mut cr_out);

    let mut cr_ma1 = vec![f64::NAN; n];
    let mut cr_ma2 = vec![f64::NAN; n];
    let mut cr_ma3 = vec![f64::NAN; n];

    let _ = sma::sma(&cr_out, 5, &mut cr_ma1);
    let _ = sma::sma(&cr_out, 10, &mut cr_ma2);
    let _ = sma::sma(&cr_out, 20, &mut cr_ma3);

    clean_nan(&mut cr_ma1);
    clean_nan(&mut cr_ma2);
    clean_nan(&mut cr_ma3);

    (cr_out, cr_ma1, cr_ma2, cr_ma3)
}

pub fn rsi(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();

    // 1. 定义所有输出缓冲区
    let mut rsi14 = vec![f64::NAN; n];
    let mut rsi6 = vec![f64::NAN; n];
    let mut rsi12 = vec![f64::NAN; n];
    let mut rsi24 = vec![f64::NAN; n];

    // 2. 定义辅助缓冲区 (avg_gain, avg_loss)
    // 由于调用者只关心 RSI 值，这些缓冲区可以分配后忽略，但必须传入以匹配签名
    let mut avg_gain_14 = vec![f64::NAN; n];
    let mut avg_loss_14 = vec![f64::NAN; n];

    let mut avg_gain_6 = vec![f64::NAN; n];
    let mut avg_loss_6 = vec![f64::NAN; n];

    let mut avg_gain_12 = vec![f64::NAN; n];
    let mut avg_loss_12 = vec![f64::NAN; n];

    let mut avg_gain_24 = vec![f64::NAN; n];
    let mut avg_loss_24 = vec![f64::NAN; n];

    // 3. 调用 kand::rsi，传入所有必需参数
    let _ = rsi::rsi(closes, 14, &mut rsi14, &mut avg_gain_14, &mut avg_loss_14);
    let _ = rsi::rsi(closes, 6, &mut rsi6, &mut avg_gain_6, &mut avg_loss_6);
    let _ = rsi::rsi(closes, 12, &mut rsi12, &mut avg_gain_12, &mut avg_loss_12);
    let _ = rsi::rsi(closes, 24, &mut rsi24, &mut avg_gain_24, &mut avg_loss_24);

    // 4. 清理数据
    clean_nan(&mut rsi14);
    clean_nan(&mut rsi6);
    clean_nan(&mut rsi12);
    clean_nan(&mut rsi24);

    (rsi14, rsi6, rsi12, rsi24)
}

pub fn vr(closes: &[f64], volumes: &[f64], change_pcts: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut av = vec![0.0; n];
    let mut bv = vec![0.0; n];
    let mut cv = vec![0.0; n];

    for i in 0..n {
        if change_pcts[i] > 0.0 {
            av[i] = volumes[i];
        } else if change_pcts[i] < 0.0 {
            bv[i] = volumes[i];
        } else {
            cv[i] = volumes[i];
        }
    }

    let avs_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&av, 26, &mut v);
        v
    };
    let bvs_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&bv, 26, &mut v);
        v
    };
    let cvs_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&cv, 26, &mut v);
        v
    };

    let mut vr_out = vec![0.0; n];
    for i in 0..n {
        let avs = if avs_sma[i].is_nan() {
            f64::NAN
        } else {
            avs_sma[i] * 26.0
        };
        let bvs = if bvs_sma[i].is_nan() {
            f64::NAN
        } else {
            bvs_sma[i] * 26.0
        };
        let cvs = if cvs_sma[i].is_nan() {
            f64::NAN
        } else {
            cvs_sma[i] * 26.0
        };

        let denom = bvs + cvs / 2.0;
        if denom != 0.0 && !denom.is_nan() {
            vr_out[i] = (avs + cvs / 2.0) / denom * 100.0;
        }
    }

    clean_nan(&mut vr_out);
    clean_inf(&mut vr_out);

    let mut vr6_sma = vec![f64::NAN; n];
    let _ = sma::sma(&vr_out, 6, &mut vr6_sma);
    clean_nan(&mut vr6_sma);

    (vr_out, vr6_sma)
}

pub fn atr(highs: &[f64], lows: &[f64], closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let mut atr_out = vec![f64::NAN; n];
    let mut tr_out = vec![f64::NAN; n];

    let _ = atr::atr(highs, lows, closes, 14, &mut atr_out);
    let _ = trange::trange(highs, lows, closes, &mut tr_out);

    clean_nan(&mut atr_out);
    clean_nan(&mut tr_out);

    (atr_out, tr_out)
}

pub fn dmi(
    highs: &[f64],
    lows: &[f64],
    closes: &[f64],
    _atr: &[f64],
) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = highs.len();

    // 1. 定义最终输出缓冲区
    let mut pdi = vec![f64::NAN; n];
    let mut mdi = vec![f64::NAN; n];
    let mut dx = vec![f64::NAN; n];
    let mut adx = vec![f64::NAN; n];
    let mut adxr = vec![f64::NAN; n];

    // 2. 定义中间结果缓冲区 (Smoothed +DM, -DM, TR)
    // 这些缓冲区必须存在以匹配 kand 函数的签名，即使我们不需要它们的最终值
    let mut smoothed_plus_dm = vec![f64::NAN; n];
    let mut smoothed_minus_dm = vec![f64::NAN; n];
    let mut smoothed_tr = vec![f64::NAN; n];

    // adxr 还需要一个 adx 的中间缓冲区 (如果它的签名要求单独的输出 adx)
    // 根据提供的 adxr 签名: output_adx: &mut [TAFloat]
    let mut adx_intermediate = vec![f64::NAN; n];

    // 3. 调用 kand 函数，传入所有必需参数

    // plus_di 需要: output_plus_di, output_smoothed_plus_dm, output_smoothed_tr
    let _ = kand::ohlcv::plus_di::plus_di(
        highs,
        lows,
        closes,
        14,
        &mut pdi,
        &mut smoothed_plus_dm,
        &mut smoothed_tr,
    );

    // minus_di 需要: output_minus_di, output_smoothed_minus_dm, output_smoothed_tr
    let _ = kand::ohlcv::minus_di::minus_di(
        highs,
        lows,
        closes,
        14,
        &mut mdi,
        &mut smoothed_minus_dm,
        &mut smoothed_tr,
    );

    // dx 需要: output_dx, output_smoothed_plus_dm, output_smoothed_minus_dm, output_smoothed_tr
    let _ = kand::ohlcv::dx::dx(
        highs,
        lows,
        closes,
        14,
        &mut dx,
        &mut smoothed_plus_dm,
        &mut smoothed_minus_dm,
        &mut smoothed_tr,
    );

    // adx 需要: output_adx, output_smoothed_plus_dm, output_smoothed_minus_dm, output_smoothed_tr
    let _ = kand::ohlcv::adx::adx(
        highs,
        lows,
        closes,
        14,
        &mut adx,
        &mut smoothed_plus_dm,
        &mut smoothed_minus_dm,
        &mut smoothed_tr,
    );

    // adxr 需要: output_adxr, output_adx, output_smoothed_plus_dm, output_smoothed_minus_dm, output_smoothed_tr
    let _ = kand::ohlcv::adxr::adxr(
        highs,
        lows,
        closes,
        14,
        &mut adxr,
        &mut adx_intermediate,
        &mut smoothed_plus_dm,
        &mut smoothed_minus_dm,
        &mut smoothed_tr,
    );

    // 4. 清理数据
    clean_nan(&mut pdi);
    clean_nan(&mut mdi);
    clean_nan(&mut dx);
    clean_nan(&mut adx);
    clean_nan(&mut adxr);

    (pdi, mdi, dx, adx, adxr)
}

/// Dmi的 StockStats 版本实现
pub fn dmi_stock_stats(
    highs: &[f64],
    lows: &[f64],
    _closes: &[f64],
    atr_in: &[f64],
) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let high_delta = diff(highs);
    let mut low_delta = diff(lows);
    for v in low_delta.iter_mut() {
        *v = -*v;
    }

    let mut high_m = vec![0.0; n];
    let mut low_m = vec![0.0; n];
    for i in 0..n {
        high_m[i] = (high_delta[i].abs() + high_delta[i]) / 2.0;
        low_m[i] = (low_delta[i].abs() + low_delta[i]) / 2.0;
    }

    let wg_high = where_greater(&high_m, &low_m);
    let wg_low = where_greater(&low_m, &high_m);

    let mut pdm = vec![f64::NAN; n];
    let mut mdm = vec![f64::NAN; n];
    let _ = ema::ema(&wg_high, 14, None, &mut pdm);
    let _ = ema::ema(&wg_low, 14, None, &mut mdm);
    clean_nan(&mut pdm);
    clean_nan(&mut mdm);

    let mut pdi = vec![0.0; n];
    let mut mdi = vec![0.0; n];
    for i in 0..n {
        if atr_in[i] != 0.0 {
            pdi[i] = pdm[i] / atr_in[i] * 100.0;
            mdi[i] = mdm[i] / atr_in[i] * 100.0;
        }
    }
    clean_inf(&mut pdi);
    clean_inf(&mut mdi);

    let mut dx = vec![0.0; n];
    for i in 0..n {
        let sum = pdi[i] + mdi[i];
        if sum != 0.0 {
            dx[i] = (pdi[i] - mdi[i]).abs() / sum * 100.0;
        }
    }
    clean_inf(&mut dx);

    let mut adx = vec![f64::NAN; n];
    let mut adxr = vec![f64::NAN; n];
    let _ = ema::ema(&dx, 6, None, &mut adx);
    let _ = ema::ema(&adx, 6, None, &mut adxr);
    clean_nan(&mut adx);
    clean_nan(&mut adxr);

    (pdi, mdi, dx, adx, adxr)
}

pub fn wr(highs: &[f64], lows: &[f64], closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let mut wr6 = vec![f64::NAN; n];
    let mut wr10 = vec![f64::NAN; n];
    let mut wr14 = vec![f64::NAN; n];

    // 为每个周期调用补充缺失的最高价和最低价输出缓冲区
    let mut highest_high_6 = vec![f64::NAN; n];
    let mut lowest_low_6 = vec![f64::NAN; n];
    let _ = willr::willr(
        highs,
        lows,
        closes,
        6,
        &mut wr6,
        &mut highest_high_6,
        &mut lowest_low_6,
    );

    let mut highest_high_10 = vec![f64::NAN; n];
    let mut lowest_low_10 = vec![f64::NAN; n];
    let _ = willr::willr(
        highs,
        lows,
        closes,
        10,
        &mut wr10,
        &mut highest_high_10,
        &mut lowest_low_10,
    );

    let mut highest_high_14 = vec![f64::NAN; n];
    let mut lowest_low_14 = vec![f64::NAN; n];
    let _ = willr::willr(
        highs,
        lows,
        closes,
        14,
        &mut wr14,
        &mut highest_high_14,
        &mut lowest_low_14,
    );

    clean_nan(&mut wr6);
    clean_nan(&mut wr10);
    clean_nan(&mut wr14);

    (wr6, wr10, wr14)
}

/// WillR - 东方财富版本
pub fn wr_em(highs: &[f64], lows: &[f64], closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let (mut wr6, mut wr10, mut wr14) = wr(highs, lows, closes);
    for i in 0..wr6.len() {
        wr6[i] = -wr6[i];
        wr10[i] = -wr10[i];
        wr14[i] = -wr14[i];
    }
    (wr6, wr10, wr14)
}

pub fn cci(highs: &[f64], lows: &[f64], closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let mut cci14 = vec![f64::NAN; n];
    let mut cci84 = vec![f64::NAN; n];

    // 为 period 14 创建缺失的输出缓冲区
    let mut tp_14 = vec![f64::NAN; n];
    let mut tp_sma_14 = vec![f64::NAN; n];
    let mut mean_dev_14 = vec![f64::NAN; n];

    let _ = cci::cci(
        highs,
        lows,
        closes,
        14,
        &mut cci14,
        &mut tp_14,
        &mut tp_sma_14,
        &mut mean_dev_14,
    );

    // 为 period 84 创建缺失的输出缓冲区
    let mut tp_84 = vec![f64::NAN; n];
    let mut tp_sma_84 = vec![f64::NAN; n];
    let mut mean_dev_84 = vec![f64::NAN; n];

    let _ = cci::cci(
        highs,
        lows,
        closes,
        84,
        &mut cci84,
        &mut tp_84,
        &mut tp_sma_84,
        &mut mean_dev_84,
    );

    clean_nan(&mut cci14);
    clean_nan(&mut cci84);

    (cci14, cci84)
}

pub fn dma(closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut ma10 = vec![f64::NAN; n];
    let mut ma50 = vec![f64::NAN; n];

    let _ = sma::sma(closes, 10, &mut ma10);
    let _ = sma::sma(closes, 50, &mut ma50);
    clean_nan(&mut ma10);
    clean_nan(&mut ma50);

    let mut dma_out = vec![0.0; n];
    for i in 0..n {
        dma_out[i] = ma10[i] - ma50[i];
    }

    let mut dma10_sma = vec![f64::NAN; n];
    let _ = sma::sma(&dma_out, 10, &mut dma10_sma);
    clean_nan(&mut dma10_sma);

    (dma_out, dma10_sma)
}

pub fn tema(closes: &[f64]) -> Vec<f64> {
    let n = closes.len();
    let mut tema_out = vec![f64::NAN; n];

    //新增三个缓冲区用于接收中间 EMA 结果
    let mut ema1_out = vec![f64::NAN; n];
    let mut ema2_out = vec![f64::NAN; n];
    let mut ema3_out = vec![f64::NAN; n];

    //传入所有 6 个参数以匹配 kand::ohlcv::tema 的签名
    let _ = tema::tema(
        closes,
        14,
        &mut tema_out,
        &mut ema1_out,
        &mut ema2_out,
        &mut ema3_out,
    );

    clean_nan(&mut tema_out);
    tema_out
}

pub fn mfi(highs: &[f64], lows: &[f64], closes: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let mut mfi_out = vec![f64::NAN; n];

    // 新增缺失的输出缓冲区
    let mut typ_prices = vec![f64::NAN; n];
    let mut money_flows = vec![f64::NAN; n];
    let mut pos_flows = vec![f64::NAN; n];
    let mut neg_flows = vec![f64::NAN; n];

    // 传入所有 9 个参数以匹配 kand::ohlcv::mfi 的签名
    let _ = mfi::mfi(
        highs,
        lows,
        closes,
        volumes,
        14,
        &mut mfi_out,
        &mut typ_prices,
        &mut money_flows,
        &mut pos_flows,
        &mut neg_flows,
    );

    clean_nan(&mut mfi_out);

    let mut mfisma = vec![f64::NAN; n];
    let _ = sma::sma(&mfi_out, 6, &mut mfisma);
    clean_nan(&mut mfisma);

    (mfi_out, mfisma)
}

pub fn vwma(closes: &[f64], volumes: &[f64], turnovers: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();

    let tpv14_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(turnovers, 14, &mut v);
        v
    };
    let vol14_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(volumes, 14, &mut v);
        v
    };

    let mut vwma_out = vec![0.0; n];
    for i in 0..n {
        let tpv14 = if tpv14_sma[i].is_nan() {
            f64::NAN
        } else {
            tpv14_sma[i] * 14.0
        };
        let vol14 = if vol14_sma[i].is_nan() {
            f64::NAN
        } else {
            vol14_sma[i] * 14.0
        };

        if vol14 != 0.0 && !vol14.is_nan() {
            vwma_out[i] = tpv14 / vol14;
        }
    }
    clean_inf(&mut vwma_out);

    let mut mvwma = vec![f64::NAN; n];
    let _ = sma::sma(&vwma_out, 6, &mut mvwma);
    clean_nan(&mut mvwma);

    (vwma_out, mvwma)
}

pub fn ppo(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut ema12 = vec![f64::NAN; n];
    let mut ema26 = vec![f64::NAN; n];

    let _ = ema::ema(closes, 12, None, &mut ema12);
    let _ = ema::ema(closes, 26, None, &mut ema26);

    let mut ppo_out = vec![0.0; n];
    for i in 0..n {
        if ema26[i] != 0.0 && !ema26[i].is_nan() {
            ppo_out[i] = (ema12[i] - ema26[i]) / ema26[i] * 100.0;
        } else {
            ppo_out[i] = f64::NAN;
        }
    }
    clean_nan(&mut ppo_out);

    let mut ppos = vec![f64::NAN; n];
    let _ = ema::ema(&ppo_out, 9, None, &mut ppos);
    clean_nan(&mut ppos);

    let mut ppoh = vec![0.0; n];
    for i in 0..n {
        ppoh[i] = ppo_out[i] - ppos[i];
    }

    (ppo_out, ppos, ppoh)
}

pub fn stochrsi(closes: &[f64], rsi_in: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let rsi_min = rolling_min(rsi_in, 14);
    let rsi_max = rolling_max(rsi_in, 14);

    let mut stochrsi_k = vec![0.0; n];
    for i in 0..n {
        let diff = rsi_max[i] - rsi_min[i];
        if diff != 0.0 && !diff.is_nan() {
            stochrsi_k[i] = (rsi_in[i] - rsi_min[i]) / diff * 100.0;
        } else {
            stochrsi_k[i] = f64::NAN;
        }
    }
    clean_inf(&mut stochrsi_k);

    let mut stochrsi_d = vec![f64::NAN; n];
    let _ = sma::sma(&stochrsi_k, 3, &mut stochrsi_d);
    clean_nan(&mut stochrsi_d);

    (stochrsi_k, stochrsi_d)
}

pub fn wt(closes: &[f64], m_price_in: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut esa = vec![f64::NAN; n];
    let _ = ema::ema(m_price_in, 10, None, &mut esa);
    clean_nan(&mut esa);

    let mut abs_diff = vec![0.0; n];
    for i in 0..n {
        abs_diff[i] = (m_price_in[i] - esa[i]).abs();
    }

    let mut esa_d = vec![f64::NAN; n];
    let _ = ema::ema(&abs_diff, 10, None, &mut esa_d);
    clean_nan(&mut esa_d);

    let mut esa_ci = vec![0.0; n];
    for i in 0..n {
        let denom = 0.015 * esa_d[i];
        if denom != 0.0 && !denom.is_nan() {
            esa_ci[i] = (m_price_in[i] - esa[i]) / denom;
        } else {
            esa_ci[i] = f64::NAN;
        }
    }
    clean_inf(&mut esa_ci);

    let mut wt1 = vec![f64::NAN; n];
    let _ = ema::ema(&esa_ci, 21, None, &mut wt1);
    clean_nan(&mut wt1);

    let mut wt2 = vec![f64::NAN; n];
    let _ = sma::sma(&wt1, 4, &mut wt2);
    clean_nan(&mut wt2);

    (wt1, wt2)
}

pub fn supertrend(
    highs: &[f64],
    lows: &[f64],
    closes: &[f64],
    atr_in: &[f64],
) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = highs.len();
    let mut m_atr = vec![0.0; n];
    let mut hl_avg = vec![0.0; n];
    let mut b_ub = vec![0.0; n];
    let mut b_lb = vec![0.0; n];

    for i in 0..n {
        m_atr[i] = atr_in[i] * 3.0;
        hl_avg[i] = (highs[i] + lows[i]) / 2.0;
        b_ub[i] = hl_avg[i] + m_atr[i];
        b_lb[i] = hl_avg[i] - m_atr[i];
    }

    let mut ub = vec![0.0; n];
    let mut lb = vec![0.0; n];
    let mut st = vec![0.0; n];

    if n == 0 {
        return (ub, lb, st);
    }

    ub[0] = b_ub[0];
    lb[0] = b_lb[0];
    st[0] = if closes[0] <= ub[0] { ub[0] } else { lb[0] };

    for i in 1..n {
        ub[i] = if b_ub[i] < ub[i - 1] || closes[i - 1] > ub[i - 1] {
            b_ub[i]
        } else {
            ub[i - 1]
        };
        lb[i] = if b_lb[i] > lb[i - 1] || closes[i - 1] < lb[i - 1] {
            b_lb[i]
        } else {
            lb[i - 1]
        };

        const EPSILON: f64 = 1e-10;
        if (st[i - 1] - ub[i - 1]).abs() < EPSILON {
            st[i] = if closes[i] <= ub[i] { ub[i] } else { lb[i] };
        } else {
            st[i] = if closes[i] > lb[i] { lb[i] } else { ub[i] };
        }
    }

    (ub, lb, st)
}

pub fn roc(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut roc_out = vec![f64::NAN; n];
    let mut rocma = vec![f64::NAN; n];
    let mut rocema = vec![f64::NAN; n];

    let _ = roc::roc(closes, 12, &mut roc_out);
    let _ = sma::sma(&roc_out, 6, &mut rocma);
    let _ = ema::ema(&roc_out, 9, None, &mut rocema);

    clean_nan(&mut roc_out);
    clean_nan(&mut rocma);
    clean_nan(&mut rocema);

    (roc_out, rocma, rocema)
}

pub fn psy(closes: &[f64], prev_closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut price_up = vec![0.0; n];
    for i in 0..n {
        if closes[i] > prev_closes[i] {
            price_up[i] = 1.0;
        }
    }

    let price_up_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&price_up, 12, &mut v);
        v
    };

    let mut psy_out = vec![0.0; n];
    for i in 0..n {
        let sum = if price_up_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            price_up_sum_sma[i] * 12.0
        };
        psy_out[i] = sum / 12.0 * 100.0;
    }

    let mut psyma = vec![f64::NAN; n];
    let _ = sma::sma(&psy_out, 6, &mut psyma);
    clean_nan(&mut psyma);

    (psy_out, psyma)
}

pub fn brar(
    closes: &[f64],
    highs: &[f64],
    lows: &[f64],
    opens: &[f64],
    prev_closes: &[f64],
) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut h_o = vec![0.0; n];
    let mut o_l = vec![0.0; n];
    let mut h_cy = vec![0.0; n];
    let mut cy_l = vec![0.0; n];

    for i in 0..n {
        h_o[i] = highs[i] - opens[i];
        o_l[i] = opens[i] - lows[i];
        h_cy[i] = highs[i] - prev_closes[i];
        cy_l[i] = prev_closes[i] - lows[i];
    }

    let ho_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&h_o, 26, &mut v);
        v
    };
    let ol_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&o_l, 26, &mut v);
        v
    };

    let mut ar = vec![0.0; n];
    for i in 0..n {
        let ho_sum = if ho_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            ho_sum_sma[i] * 26.0
        };
        let ol_sum = if ol_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            ol_sum_sma[i] * 26.0
        };
        if ol_sum != 0.0 && !ol_sum.is_nan() {
            ar[i] = ho_sum / ol_sum * 100.0;
        }
    }
    clean_inf(&mut ar);

    let hcy_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&h_cy, 26, &mut v);
        v
    };
    let cyl_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&cy_l, 26, &mut v);
        v
    };

    let mut br = vec![0.0; n];
    for i in 0..n {
        let hcy_sum = if hcy_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            hcy_sum_sma[i] * 26.0
        };
        let cyl_sum = if cyl_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            cyl_sum_sma[i] * 26.0
        };
        if cyl_sum != 0.0 && !cyl_sum.is_nan() {
            br[i] = hcy_sum / cyl_sum * 100.0;
        }
    }
    clean_inf(&mut br);

    (br, ar)
}

pub fn emv(closes: &[f64], highs: &[f64], lows: &[f64], turnovers: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let prev_high = shift(highs, 1, 0.0);
    let prev_low = shift(lows, 1, 0.0);

    let mut hl_avg = vec![0.0; n];
    let mut phl_avg = vec![0.0; n];
    for i in 0..n {
        hl_avg[i] = (highs[i] + lows[i]) / 2.0;
        phl_avg[i] = (prev_high[i] + prev_low[i]) / 2.0;
    }

    let mut h_l = vec![0.0; n];
    for i in 0..n {
        h_l[i] = highs[i] - lows[i];
    }

    let mut emva_em = vec![0.0; n];
    for i in 0..n {
        if turnovers[i] != 0.0 {
            emva_em[i] = (hl_avg[i] - phl_avg[i]) * h_l[i] / turnovers[i];
        }
    }

    let emva_em_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&emva_em, 14, &mut v);
        v
    };
    let mut emv_out = vec![0.0; n];
    for i in 0..n {
        emv_out[i] = if emva_em_sum_sma[i].is_nan() {
            f64::NAN
        } else {
            emva_em_sum_sma[i] * 14.0
        };
    }
    clean_nan(&mut emv_out);

    let mut emva = vec![f64::NAN; n];
    let _ = sma::sma(&emv_out, 9, &mut emva);
    clean_nan(&mut emva);

    (emv_out, emva)
}

pub fn bias(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut ma6 = vec![f64::NAN; n];
    let mut ma12 = vec![f64::NAN; n];
    let mut ma24 = vec![f64::NAN; n];

    let _ = sma::sma(closes, 6, &mut ma6);
    let _ = sma::sma(closes, 12, &mut ma12);
    let _ = sma::sma(closes, 24, &mut ma24);

    clean_nan(&mut ma6);
    clean_nan(&mut ma12);
    clean_nan(&mut ma24);

    let mut bias6 = vec![0.0; n];
    let mut bias12 = vec![0.0; n];
    let mut bias24 = vec![0.0; n];

    for i in 0..n {
        if ma6[i] != 0.0 {
            bias6[i] = (closes[i] - ma6[i]) / ma6[i] * 100.0;
        }
        if ma12[i] != 0.0 {
            bias12[i] = (closes[i] - ma12[i]) / ma12[i] * 100.0;
        }
        if ma24[i] != 0.0 {
            bias24[i] = (closes[i] - ma24[i]) / ma24[i] * 100.0;
        }
    }

    clean_inf(&mut bias6);
    clean_inf(&mut bias12);
    clean_inf(&mut bias24);

    (bias6, bias12, bias24)
}

pub fn dpo(closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut c_m11 = vec![f64::NAN; n];
    let _ = sma::sma(closes, 11, &mut c_m11);
    clean_nan(&mut c_m11);

    let shifted_c_m11 = shift(&c_m11, 1, 0.0);
    let mut dpo_out = vec![0.0; n];
    for i in 0..n {
        dpo_out[i] = closes[i] - shifted_c_m11[i];
    }

    let mut madpo = vec![f64::NAN; n];
    let _ = sma::sma(&dpo_out, 6, &mut madpo);
    clean_nan(&mut madpo);

    (dpo_out, madpo)
}

pub fn vhf(closes: &[f64], prev_closes: &[f64]) -> Vec<f64> {
    let n = closes.len();
    let max_close28 = rolling_max(closes, 28);
    let min_close28 = rolling_min(closes, 28);

    let mut hcp_lcp = vec![0.0; n];
    for i in 0..n {
        hcp_lcp[i] = max_close28[i] - min_close28[i];
    }

    let mut abs_diff_close = vec![0.0; n];
    for i in 0..n {
        abs_diff_close[i] = (closes[i] - prev_closes[i]).abs();
    }

    let sum_abs_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&abs_diff_close, 28, &mut v);
        v
    };

    let mut vhf_out = vec![0.0; n];
    for i in 0..n {
        let sum_abs = if sum_abs_sma[i].is_nan() {
            f64::NAN
        } else {
            sum_abs_sma[i] * 28.0
        };
        if sum_abs != 0.0 && !sum_abs.is_nan() {
            vhf_out[i] = hcp_lcp[i] / sum_abs;
        }
    }
    clean_inf(&mut vhf_out);

    vhf_out
}

pub fn rvi(
    closes: &[f64],
    highs: &[f64],
    lows: &[f64],
    opens: &[f64],
    prev_closes: &[f64],
) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let prev_high = shift(highs, 1, 0.0);
    let prev_low = shift(lows, 1, 0.0);

    let mut rvi_x = vec![0.0; n];
    let mut rvi_y = vec![0.0; n];

    for i in 0..n {
        let open_shift1 = safe_shift(opens, i, 1);
        let close_shift2 = safe_shift(closes, i, 2);
        let open_shift2 = safe_shift(opens, i, 2);
        let close_shift3 = safe_shift(closes, i, 3);
        let open_shift3 = safe_shift(opens, i, 3);
        let high_shift2 = safe_shift(highs, i, 2);
        let low_shift2 = safe_shift(lows, i, 2);
        let high_shift3 = safe_shift(highs, i, 3);
        let low_shift3 = safe_shift(lows, i, 3);

        rvi_x[i] = ((closes[i] - opens[i])
            + 2.0 * (prev_closes[i] - open_shift1)
            + 2.0 * (close_shift2 - open_shift2)
            + (close_shift3 - open_shift3))
            / 6.0;

        rvi_y[i] = ((highs[i] - lows[i])
            + 2.0 * (prev_high[i] - prev_low[i])
            + 2.0 * (high_shift2 - low_shift2)
            + (high_shift3 - low_shift3))
            / 6.0;
    }

    let mut rvi_ma10_x = vec![f64::NAN; n];
    let mut rvi_ma10_y = vec![f64::NAN; n];
    let _ = sma::sma(&rvi_x, 10, &mut rvi_ma10_x);
    let _ = sma::sma(&rvi_y, 10, &mut rvi_ma10_y);

    let mut rvi_out = vec![0.0; n];
    for i in 0..n {
        if rvi_ma10_y[i] != 0.0 && !rvi_ma10_y[i].is_nan() {
            rvi_out[i] = rvi_ma10_x[i] / rvi_ma10_y[i];
        }
    }
    clean_inf(&mut rvi_out);

    let mut rvis = vec![0.0; n];
    for i in 0..n {
        let v0 = rvi_out[i];
        let v1 = safe_shift(&rvi_out, i, 1);
        let v2 = safe_shift(&rvi_out, i, 2);
        let v3 = safe_shift(&rvi_out, i, 3);
        rvis[i] = (v0 + 2.0 * v1 + 2.0 * v2 + v3) / 6.0;
    }
    clean_nan(&mut rvis);

    (rvi_out, rvis)
}

pub fn fi(closes: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut fi_out = vec![0.0; n];
    for i in 1..n {
        fi_out[i] = (closes[i] - closes[i - 1]) * volumes[i];
    }

    let mut force2 = vec![f64::NAN; n];
    let mut force13 = vec![f64::NAN; n];
    let _ = ema::ema(&fi_out, 2, None, &mut force2);
    let _ = ema::ema(&fi_out, 13, None, &mut force13);

    clean_nan(&mut force2);
    clean_nan(&mut force13);

    (fi_out, force2, force13)
}

pub fn ene(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut ma10 = vec![f64::NAN; n];
    let _ = sma::sma(closes, 10, &mut ma10);

    let mut ene_ue = vec![0.0; n];
    let mut ene_le = vec![0.0; n];
    let mut ene_mid = vec![0.0; n];

    for i in 0..n {
        ene_ue[i] = 1.11 * ma10[i];
        ene_le[i] = 0.91 * ma10[i];
        ene_mid[i] = (ene_ue[i] + ene_le[i]) / 2.0;
    }

    (ene_ue, ene_mid, ene_le)
}

pub fn vol(_closes: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = volumes.len();
    let mut vol5 = vec![f64::NAN; n];
    let mut vol10 = vec![f64::NAN; n];

    let _ = sma::sma(volumes, 5, &mut vol5);
    let _ = sma::sma(volumes, 10, &mut vol10);

    clean_nan(&mut vol5);
    clean_nan(&mut vol10);

    (vol5, vol10)
}

pub fn ma(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut ma5 = vec![f64::NAN; n];
    let mut ma10 = vec![f64::NAN; n];
    let mut ma20 = vec![f64::NAN; n];
    let mut ma30 = vec![f64::NAN; n];
    let mut ma60 = vec![f64::NAN; n];
    let mut ma200 = vec![f64::NAN; n];

    let _ = sma::sma(closes, 5, &mut ma5);
    let _ = sma::sma(closes, 10, &mut ma10);
    let _ = sma::sma(closes, 20, &mut ma20);
    let _ = sma::sma(closes, 30, &mut ma30);
    let _ = sma::sma(closes, 60, &mut ma60);
    let _ = sma::sma(closes, 200, &mut ma200);

    clean_nan(&mut ma5);
    clean_nan(&mut ma10);
    clean_nan(&mut ma20);
    clean_nan(&mut ma30);
    clean_nan(&mut ma60);
    clean_nan(&mut ma200);

    (ma5, ma10, ma20, ma30, ma60, ma200)
}

pub fn expma(closes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut expma12 = vec![f64::NAN; n];
    let mut expma50 = vec![f64::NAN; n];
    let _ = ema::ema(closes, 12, None, &mut expma12);
    let _ = ema::ema(closes, 50, None, &mut expma50);
    clean_nan(&mut expma12);
    clean_nan(&mut expma50);
    (expma12, expma50)
}

pub fn obv_calc(closes: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    let mut obv_out = vec![f64::NAN; n];
    let _ = obv::obv(closes, volumes, &mut obv_out);

    let mut obv_ma = vec![f64::NAN; n];
    let _ = sma::sma(&obv_out, 30, &mut obv_ma);

    clean_nan(&mut obv_out);
    clean_nan(&mut obv_ma);

    (obv_out, obv_ma)
}

pub fn sar_calc(highs: &[f64], lows: &[f64]) -> Vec<f64> {
    let n = highs.len();
    let mut sar_out = vec![f64::NAN; n];
    let mut is_long = vec![false; n];
    let mut af = vec![f64::NAN; n];
    let mut ep = vec![f64::NAN; n];
    let _ = sar::sar(highs, lows, 0.02, 0.2, &mut sar_out, &mut is_long, &mut af, &mut ep);
    clean_nan(&mut sar_out);
    sar_out
}

pub fn bbi(closes: &[f64]) -> Vec<f64> {
    let n = closes.len();
    let mut ma3 = vec![f64::NAN; n];
    let mut ma6 = vec![f64::NAN; n];
    let mut ma12 = vec![f64::NAN; n];
    let mut ma24 = vec![f64::NAN; n];

    let _ = sma::sma(closes, 3, &mut ma3);
    let _ = sma::sma(closes, 6, &mut ma6);
    let _ = sma::sma(closes, 12, &mut ma12);
    let _ = sma::sma(closes, 24, &mut ma24);

    let mut bbi_out = vec![f64::NAN; n];
    for i in 0..n {
        if ma3[i].is_finite() && ma6[i].is_finite() && ma12[i].is_finite() && ma24[i].is_finite() {
            bbi_out[i] = (ma3[i] + ma6[i] + ma12[i] + ma24[i]) / 4.0;
        }
    }

    clean_nan(&mut bbi_out);
    bbi_out
}

// ================= 东方财富版指标函数 =================

/// DMI - 东方财富/通达信版本
/// PDI = SUM(+DM,14) / SUM(TR,14) * 100
/// MDI = SUM(-DM,14) / SUM(TR,14) * 100
/// DX = |PDI - MDI| / (PDI + MDI) * 100
/// ADX = SMA(DX,6,1)（Wilder 平滑）
/// ADXR = (ADX + REF(ADX,6)) / 2
pub fn dmi_em(
    highs: &[f64],
    lows: &[f64],
    closes: &[f64],
) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = highs.len();
    const DI_PERIOD: usize = 14;
    const ADX_PERIOD: usize = 6;

    let mut tr = vec![0.0; n];
    let mut plus_dm = vec![0.0; n];
    let mut minus_dm = vec![0.0; n];

    for i in 0..n {
        if i == 0 {
            tr[i] = highs[i] - lows[i];
        } else {
            let hl = highs[i] - lows[i];
            let hc = (highs[i] - closes[i - 1]).abs();
            let lc = (lows[i] - closes[i - 1]).abs();
            tr[i] = hl.max(hc).max(lc);
            let hd = highs[i] - highs[i - 1];
            let ld = lows[i - 1] - lows[i];
            if hd > 0.0 && hd > ld {
                plus_dm[i] = hd;
            }
            if ld > 0.0 && ld > hd {
                minus_dm[i] = ld;
            }
        }
    }

    let tr_sum = rolling_sum(&tr, DI_PERIOD);
    let plus_dm_sum = rolling_sum(&plus_dm, DI_PERIOD);
    let minus_dm_sum = rolling_sum(&minus_dm, DI_PERIOD);

    let mut pdi = vec![0.0; n];
    let mut mdi = vec![0.0; n];
    for i in 0..n {
        let trs = tr_sum[i];
        if trs.is_finite() && trs != 0.0 {
            pdi[i] = plus_dm_sum[i] / trs * 100.0;
            mdi[i] = minus_dm_sum[i] / trs * 100.0;
        }
    }
    clean_inf(&mut pdi);
    clean_inf(&mut mdi);

    let mut dx = vec![f64::NAN; n];
    for i in 0..n {
        let sum = pdi[i] + mdi[i];
        if sum > 0.0 {
            dx[i] = (pdi[i] - mdi[i]).abs() / sum * 100.0;
        }
    }
    clean_inf(&mut dx);

    // ADX = SMA(DX,6,1) — Wilder 平滑
    let mut adx = vec![f64::NAN; n];
    for i in 0..n {
        if !dx[i].is_finite() {
            continue;
        }
        if i == 0 || !adx[i - 1].is_finite() {
            adx[i] = dx[i];
        } else {
            adx[i] = (dx[i] + adx[i - 1] * (ADX_PERIOD as f64 - 1.0)) / ADX_PERIOD as f64;
        }
    }
    clean_nan(&mut adx);

    // ADXR = (ADX + REF(ADX,6)) / 2
    let adx_shifted = shift(&adx, ADX_PERIOD, f64::NAN);
    let mut adxr = vec![f64::NAN; n];
    for i in 0..n {
        if adx[i].is_finite() && adx_shifted[i].is_finite() {
            adxr[i] = (adx[i] + adx_shifted[i]) / 2.0;
        }
    }
    clean_nan(&mut adxr);

    (pdi, mdi, dx, adx, adxr)
}

/// OBV - 东方财富版本，首日 OBV=volumes[0]，后按收盘涨跌累积成交量
pub fn obv_em_calc(closes: &[f64], volumes: &[f64]) -> (Vec<f64>, Vec<f64>) {
    let n = closes.len();
    if n == 0 {
        return (Vec::new(), Vec::new());
    }
    let mut obv_out = vec![f64::NAN; n];

    obv_out[0] = volumes[0];
    for i in 1..n {
        if closes[i] > closes[i - 1] {
            obv_out[i] = obv_out[i - 1] + volumes[i];
        } else if closes[i] < closes[i - 1] {
            obv_out[i] = obv_out[i - 1] - volumes[i];
        } else {
            obv_out[i] = obv_out[i - 1];
        }
    }

    let mut obv_ma = vec![f64::NAN; n];
    let _ = sma::sma(&obv_out, 30, &mut obv_ma);
    clean_nan(&mut obv_ma);

    (obv_out, obv_ma)
}

/// CR - 东方财富版本
/// CR 主值算法不变（SMA(h_m,26)*26/SMA(m_l,26)*26*100），
/// 三条均线周期改为 10/20/40，各前移 M/2.5+1 位
pub fn cr_em(closes: &[f64], highs: &[f64], lows: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    if n == 0 {
        return (Vec::new(), Vec::new(), Vec::new(), Vec::new());
    }

    let mut m_price = vec![0.0; n];
    for i in 0..n {
        m_price[i] = (highs[i] + lows[i]) / 2.0;
    }

    let m_price_sf1 = shift(&m_price, 1, m_price[0]);

    let mut h_m = vec![0.0; n];
    let mut m_l = vec![0.0; n];
    for i in 0..n {
        h_m[i] = if highs[i] > m_price_sf1[i] { highs[i] - m_price_sf1[i] } else { 0.0 };
        m_l[i] = if m_price_sf1[i] > lows[i] { m_price_sf1[i] - lows[i] } else { 0.0 };
    }

    let hm_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&h_m, 26, &mut v);
        v
    };
    let ml_sum_sma = {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&m_l, 26, &mut v);
        v
    };

    let mut cr_out = vec![0.0; n];
    for i in 0..n {
        let hm = if hm_sum_sma[i].is_nan() { f64::NAN } else { hm_sum_sma[i] * 26.0 };
        let ml = if ml_sum_sma[i].is_nan() { f64::NAN } else { ml_sum_sma[i] * 26.0 };
        if ml.is_finite() && ml != 0.0 {
            cr_out[i] = hm / ml * 100.0;
        }
    }
    clean_nan(&mut cr_out);
    clean_inf(&mut cr_out);

    // 均线：M1=10, M2=20, M3=40，各前移 M/2.5+1 位
    let sma_ma = |period: usize| -> Vec<f64> {
        let mut v = vec![f64::NAN; n];
        let _ = sma::sma(&cr_out, period, &mut v);
        clean_nan(&mut v);
        v
    };

    let mut cr_ma1 = shift(&sma_ma(10), 5, f64::NAN);
    let mut cr_ma2 = shift(&sma_ma(20), 9, f64::NAN);
    let mut cr_ma3 = shift(&sma_ma(40), 17, f64::NAN);

    clean_nan(&mut cr_ma1);
    clean_nan(&mut cr_ma2);
    clean_nan(&mut cr_ma3);

    (cr_out, cr_ma1, cr_ma2, cr_ma3)
}

/// ROC - 东方财富版本
/// ROC = (close[i]/close[i-12] - 1) * 100
/// ROC_MA = SMA(ROC, 6) — 简单移动平均
pub fn roc_em(closes: &[f64]) -> (Vec<f64>, Vec<f64>, Vec<f64>) {
    let n = closes.len();
    const PERIOD: usize = 12;
    const MA_PERIOD: usize = 6;

    let mut roc_out = vec![f64::NAN; n];
    for i in PERIOD..n {
        if closes[i - PERIOD] != 0.0 {
            roc_out[i] = (closes[i] / closes[i - PERIOD] - 1.0) * 100.0;
        }
    }
    clean_inf(&mut roc_out);

    // ROC_MA = SMA(ROC, 6) — 简单移动平均
    let mut rocma = sma_nan_safe(&roc_out, MA_PERIOD);
    clean_nan(&mut rocma);

    let mut rocema = vec![f64::NAN; n];
    let _ = ema::ema(&roc_out, 9, None, &mut rocema);
    clean_nan(&mut rocema);

    clean_nan(&mut roc_out);

    (roc_out, rocma, rocema)
}

/// SAR - 东方财富/通达信版本
/// 步长 0.02、上限 0.2
/// 初始趋势由前两日收盘价判断，SAR 初始值取反向极值
/// 多头反转判断用 low[i] ≤ SAR，空头反转判断用 high[i] ≥ SAR
pub fn sar_em_calc(highs: &[f64], lows: &[f64], closes: &[f64]) -> Vec<f64> {
    let n = highs.len().min(lows.len()).min(closes.len());
    if n < 2 {
        return if n == 0 { vec![] } else { vec![0.0] };
    }

    let af_step = 0.02;
    let af_max = 0.2;

    let mut sar_out = vec![0.0; n];
    let mut af = af_step;
    let mut is_long: bool;
    let mut ep: f64;

    // 初始趋势：第二日收盘≥第一日收盘为多头，否则空头
    if closes[1] > closes[0] {
        is_long = true;
        ep = highs[0];
        sar_out[0] = lows[0];
    } else {
        is_long = false;
        ep = lows[0];
        sar_out[0] = highs[0];
    }

    for i in 1..n {
        if is_long {
            sar_out[i] = sar_out[i - 1] + af * (ep - sar_out[i - 1]);
            if i >= 2 {
                sar_out[i] = sar_out[i].min(lows[i - 1]).min(lows[i - 2]);
            } else {
                sar_out[i] = sar_out[i].min(lows[i - 1]);
            }
            if highs[i] > ep {
                ep = highs[i];
                af = (af + af_step).min(af_max);
            }
            if lows[i] <= sar_out[i] {
                is_long = false;
                sar_out[i] = ep;
                ep = lows[i];
                af = af_step;
            }
        } else {
            sar_out[i] = sar_out[i - 1] - af * (sar_out[i - 1] - ep);
            if i >= 2 {
                sar_out[i] = sar_out[i].max(highs[i - 1]).max(highs[i - 2]);
            } else {
                sar_out[i] = sar_out[i].max(highs[i - 1]);
            }
            if lows[i] < ep {
                ep = lows[i];
                af = (af + af_step).min(af_max);
            }
            if highs[i] >= sar_out[i] {
                is_long = true;
                sar_out[i] = ep;
                ep = highs[i];
                af = af_step;
            }
        }
    }

    sar_out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_obv_em_calc_handles_empty() {
        let (obv, ma) = obv_em_calc(&[], &[]);
        assert!(obv.is_empty());
        assert!(ma.is_empty());
    }

    #[test]
    fn test_obv_em_calc_initial_volume() {
        let closes = vec![10.0, 11.0, 10.5];
        let volumes = vec![1000.0, 1500.0, 1200.0];
        let (obv, _ma) = obv_em_calc(&closes, &volumes);
        assert_eq!(obv[0], 1000.0);
        assert_eq!(obv[1], 1000.0 + 1500.0);
        assert_eq!(obv[2], 2500.0 - 1200.0);
    }

    #[test]
    fn test_roc_em_basic_properties() {
        let closes: Vec<f64> = (1..=30).map(|i| 100.0 + i as f64).collect();
        let (roc, rocma, rocema) = roc_em(&closes);
        assert_eq!(roc.len(), 30);
        assert_eq!(roc[11], 0.0);
        let expected = (113.0 / 101.0 - 1.0) * 100.0;
        assert!((roc[12] - expected).abs() < 1e-10);
        assert!(!rocma[17].is_nan());
        assert!(!rocema[20].is_nan());
    }

    #[test]
    fn test_sar_em_calc_bullish() {
        let highs = vec![10.0, 11.0, 12.0, 13.0];
        let lows = vec![9.0, 10.0, 11.0, 12.0];
        let closes = vec![9.5, 10.5, 11.5, 12.5];
        let sar = sar_em_calc(&highs, &lows, &closes);
        assert_eq!(sar.len(), 4);
        assert_eq!(sar[0], 9.0);
        assert!(sar[1] < closes[1]);
    }

    #[test]
    fn test_sar_em_calc_bearish() {
        let highs = vec![15.0, 14.0, 13.0, 12.0];
        let lows = vec![14.0, 13.0, 12.0, 11.0];
        let closes = vec![14.5, 13.5, 12.5, 11.5];
        let sar = sar_em_calc(&highs, &lows, &closes);
        assert_eq!(sar.len(), 4);
        assert_eq!(sar[0], 15.0);
    }

    #[test]
    fn test_cr_em_properties() {
        let closes: Vec<f64> = (1..=60).map(|i| 50.0 + (i as f64).sin()).collect();
        let highs: Vec<f64> = closes.iter().map(|c| c + 1.0).collect();
        let lows: Vec<f64> = closes.iter().map(|c| c - 1.0).collect();
        let (cr, ma1, ma2, ma3) = cr_em(&closes, &highs, &lows);
        assert_eq!(cr.len(), 60);
        assert!(cr[50] > 0.0);
        assert!(!ma1[20].is_nan());
        assert!(!ma2[30].is_nan());
        assert!(!ma3[40].is_nan());
    }

    #[test]
    fn test_dmi_em_basic_structure() {
        let n = 60usize;
        let highs: Vec<f64> = (0..n).map(|i| 100.0 + (i as f64 * 0.1).sin() * 10.0 + 5.0).collect();
        let lows: Vec<f64> = (0..n).map(|i| 100.0 + (i as f64 * 0.1).sin() * 10.0 - 5.0).collect();
        let closes: Vec<f64> = (0..n).map(|i| 100.0 + (i as f64 * 0.1).sin() * 10.0).collect();
        let (pdi, mdi, dx, adx, adxr) = dmi_em(&highs, &lows, &closes);
        assert_eq!(pdi.len(), n);
        assert!(pdi[30] > 0.0 || mdi[30] > 0.0);
        assert!(adx[25] >= 0.0);
        assert!(adxr[30] >= 0.0);
    }

    #[test]
    fn test_empty_inputs() {
        let (pdi, mdi, dx, adx, adxr) = dmi_em(&[], &[], &[]);
        assert!(pdi.is_empty());
        assert!(adxr.is_empty());
        let (obv, m) = obv_em_calc(&[], &[]);
        assert!(obv.is_empty());
        let (cr, a, b, c) = cr_em(&[], &[], &[]);
        assert!(cr.is_empty());
        let (roc, rm, rema) = roc_em(&[]);
        assert!(roc.is_empty());
        assert!(sar_em_calc(&[], &[], &[]).is_empty());
    }
}
