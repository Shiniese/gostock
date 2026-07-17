use serde::{Deserialize, Serialize};

// ------------------------------------------------------------
// Kline 结构体（日K线 + 基础信息）
// ------------------------------------------------------------
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Kline {
    #[serde(rename = "股票代码")]
    pub code: String,
    #[serde(rename = "股票名称")]
    pub name: String,
    #[serde(rename = "日期")]
    pub date: String,
    #[serde(rename = "开盘价")]
    pub open: f64,
    #[serde(rename = "收盘价")]
    pub close: f64,
    #[serde(rename = "最高价")]
    pub high: f64,
    #[serde(rename = "最低价")]
    pub low: f64,
    #[serde(rename = "成交量")]
    pub volume: f64,
    #[serde(rename = "成交额")]
    pub turnover: f64,
    #[serde(rename = "涨跌幅")]
    pub change_pct: f64,
    #[serde(rename = "振幅")]
    pub amplitude: f64,
    #[serde(rename = "涨跌额")]
    pub change_amt: f64,
    #[serde(rename = "换手率")]
    pub turnover_rate: f64,
    #[serde(rename = "指标建议")]
    pub indicator_advice: String,
    #[serde(rename = "买入指数")]
    pub buy_score: i32,
    #[serde(rename = "卖出指数")]
    pub sell_score: i32,
    #[serde(rename = "指标")]
    pub stock_indicator: Option<StockIndicator>,
}

impl Kline {
    pub fn new_basic(
        code: &str,
        name: &str,
        date: &str,
        open: f64,
        close: f64,
        high: f64,
        low: f64,
        volume: f64,
        turnover: f64,
        change_pct: f64,
    ) -> Self {
        let amplitude = if open != 0.0 {
            (high - low) / open
        } else {
            0.0
        };
        let change_amt = close - open;

        Self {
            code: code.to_string(),
            name: name.to_string(),
            date: date.to_string(),
            open,
            close,
            high,
            low,
            volume,
            turnover,
            change_pct,
            amplitude,
            change_amt,
            turnover_rate: 0.0, // 需根据流通股本计算
            indicator_advice: String::new(),
            buy_score: 0,
            sell_score: 0,
            stock_indicator: None,
        }
    }

    pub fn get_field_names(&self) -> Vec<String> {
        let sample = Self {
            code: String::new(),
            name: String::new(),
            date: String::new(),
            open: 0.0,
            close: 0.0,
            high: 0.0,
            low: 0.0,
            volume: 0.0,
            turnover: 0.0,
            change_pct: 0.0,
            amplitude: 0.0,
            change_amt: 0.0,
            turnover_rate: 0.0,
            indicator_advice: String::new(),
            buy_score: 0,
            sell_score: 0,
            stock_indicator: None,
        };

        let json_value = serde_json::to_value(&sample).unwrap();
        if let serde_json::Value::Object(map) = json_value {
            map.keys().cloned().collect()
        } else {
            vec![]
        }
    }
}

// ------------------------------------------------------------
// StockIndicator 结构体（技术指标）
// ------------------------------------------------------------
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StockIndicator {
    #[serde(rename = "macd")]
    pub macd: f64,
    #[serde(rename = "macds")]
    pub macds: f64,
    #[serde(rename = "macdh")]
    pub macdh: f64,
    #[serde(rename = "kdjk")]
    pub kdjk: f64,
    #[serde(rename = "kdjd")]
    pub kdjd: f64,
    #[serde(rename = "kdjj")]
    pub kdjj: f64,
    #[serde(rename = "boll_ub")]
    pub boll_ub: f64,
    #[serde(rename = "boll")]
    pub boll: f64,
    #[serde(rename = "boll_lb")]
    pub boll_lb: f64,
    #[serde(rename = "trix")]
    pub trix: f64,
    #[serde(rename = "trix_20_sma")]
    pub trix_20_sma: f64,
    #[serde(rename = "tema")]
    pub tema: f64,
    #[serde(rename = "cr")]
    pub cr: f64,
    #[serde(rename = "cr-ma1")]
    pub cr_ma1: f64,
    #[serde(rename = "cr-ma2")]
    pub cr_ma2: f64,
    #[serde(rename = "cr-ma3")]
    pub cr_ma3: f64,
    #[serde(rename = "rsi")]
    pub rsi: f64,
    #[serde(rename = "rsi_6")]
    pub rsi6: f64,
    #[serde(rename = "rsi_12")]
    pub rsi12: f64,
    #[serde(rename = "rsi_24")]
    pub rsi24: f64,
    #[serde(rename = "vr")]
    pub vr: f64,
    #[serde(rename = "vr_6_sma")]
    pub vr_6_sma: f64,
    #[serde(rename = "roc")]
    pub roc: f64,
    #[serde(rename = "rocma")]
    pub rocma: f64,
    #[serde(rename = "rocema")]
    pub rocema: f64,
    #[serde(rename = "pdi")]
    pub pdi: f64,
    #[serde(rename = "mdi")]
    pub mdi: f64,
    #[serde(rename = "dx")]
    pub dx: f64,
    #[serde(rename = "adx")]
    pub adx: f64,
    #[serde(rename = "adxr")]
    pub adxr: f64,
    #[serde(rename = "wr_6")]
    pub wr_6: f64,
    #[serde(rename = "wr_10")]
    pub wr_10: f64,
    #[serde(rename = "wr_14")]
    pub wr_14: f64,
    #[serde(rename = "cci")]
    pub cci: f64,
    #[serde(rename = "cci_84")]
    pub cci_84: f64,
    #[serde(rename = "tr")]
    pub tr: f64,
    #[serde(rename = "atr")]
    pub atr: f64,
    #[serde(rename = "dma")]
    pub dma: f64,
    #[serde(rename = "dma_10_sma")]
    pub dma_10_sma: f64,
    #[serde(rename = "obv")]
    pub obv: f64,
    #[serde(rename = "sar")]
    pub sar: f64,
    #[serde(rename = "psy")]
    pub psy: f64,
    #[serde(rename = "psyma")]
    pub psyma: f64,
    #[serde(rename = "br")]
    pub br: f64,
    #[serde(rename = "ar")]
    pub ar: f64,
    #[serde(rename = "emv")]
    pub emv: f64,
    #[serde(rename = "emva")]
    pub emva: f64,
    #[serde(rename = "bias")]
    pub bias: f64,
    #[serde(rename = "bias_12")]
    pub bias_12: f64,
    #[serde(rename = "bias_24")]
    pub bias_24: f64,
    #[serde(rename = "mfi")]
    pub mfi: f64,
    #[serde(rename = "mfisma")]
    pub mfisma: f64,
    #[serde(rename = "vwma")]
    pub vwma: f64,
    #[serde(rename = "mvwma")]
    pub mvwma: f64,
    #[serde(rename = "ppo")]
    pub ppo: f64,
    #[serde(rename = "ppos")]
    pub ppos: f64,
    #[serde(rename = "ppoh")]
    pub ppoh: f64,
    #[serde(rename = "wt1")]
    pub wt1: f64,
    #[serde(rename = "wt2")]
    pub wt2: f64,
    #[serde(rename = "supertrend_ub")]
    pub supertrend_ub: f64,
    #[serde(rename = "supertrend")]
    pub supertrend: f64,
    #[serde(rename = "supertrend_lb")]
    pub supertrend_lb: f64,
    #[serde(rename = "dpo")]
    pub dpo: f64,
    #[serde(rename = "madpo")]
    pub madpo: f64,
    #[serde(rename = "vhf")]
    pub vhf: f64,
    #[serde(rename = "rvi")]
    pub rvi: f64,
    #[serde(rename = "rvis")]
    pub rvis: f64,
    #[serde(rename = "fi")]
    pub fi: f64,
    #[serde(rename = "force_2")]
    pub force_2: f64,
    #[serde(rename = "force_13")]
    pub force_13: f64,
    #[serde(rename = "ene_ue")]
    pub ene_ue: f64,
    #[serde(rename = "ene")]
    pub ene: f64,
    #[serde(rename = "ene_le")]
    pub ene_le: f64,
    #[serde(rename = "vol5")]
    pub vol5: f64,
    #[serde(rename = "vol10")]
    pub vol10: f64,
    #[serde(rename = "ma20")]
    pub ma20: f64,
    #[serde(rename = "ma200")]
    pub ma200: f64,
    #[serde(rename = "stochrsi_k")]
    pub stochrsi_k: f64,
    #[serde(rename = "stochrsi_d")]
    pub stochrsi_d: f64,
}
