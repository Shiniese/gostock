use serde::Deserialize;

// 自定义反序列化器，处理 "-" 或空字符串的情况
fn deserialize_f64_or_dash<'de, D>(deserializer: D) -> Result<Option<f64>, D::Error>
where
    D: serde::Deserializer<'de>,
{
    use serde::de::{self, Visitor};
    use std::fmt;

    struct F64OrDashVisitor;

    impl<'de> Visitor<'de> for F64OrDashVisitor {
        type Value = Option<f64>;

        fn expecting(&self, formatter: &mut fmt::Formatter) -> fmt::Result {
            formatter.write_str("a f64 number or '-' string")
        }

        fn visit_f64<E>(self, value: f64) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            Ok(Some(value))
        }

        fn visit_i64<E>(self, value: i64) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            Ok(Some(value as f64))
        }

        fn visit_u64<E>(self, value: u64) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            Ok(Some(value as f64))
        }

        fn visit_str<E>(self, value: &str) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            if value == "-" || value.is_empty() {
                Ok(None)
            } else {
                value.parse::<f64>().map(Some).map_err(de::Error::custom)
            }
        }

        fn visit_string<E>(self, value: String) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            self.visit_str(&value)
        }
    }

    deserializer.deserialize_any(F64OrDashVisitor)
}

#[derive(Debug, Deserialize)]
#[allow(dead_code)]
pub struct Stock {
    #[serde(rename = "f2", deserialize_with = "deserialize_f64_or_dash")]
    pub latest_price: Option<f64>,
    #[serde(rename = "f3", deserialize_with = "deserialize_f64_or_dash")]
    pub change_percent: Option<f64>,
    #[serde(rename = "f4", deserialize_with = "deserialize_f64_or_dash")]
    pub change_amount: Option<f64>,
    #[serde(rename = "f5", deserialize_with = "deserialize_f64_or_dash")]
    pub volume: Option<f64>,
    #[serde(rename = "f6", deserialize_with = "deserialize_f64_or_dash")]
    pub turnover: Option<f64>,
    #[serde(rename = "f7", deserialize_with = "deserialize_f64_or_dash")]
    pub amplitude: Option<f64>,
    #[serde(rename = "f8", deserialize_with = "deserialize_f64_or_dash")]
    pub turnover_rate: Option<f64>,
    #[serde(rename = "f9", deserialize_with = "deserialize_f64_or_dash")]
    pub dynamic_pe: Option<f64>,
    #[serde(rename = "f10", deserialize_with = "deserialize_f64_or_dash")]
    pub volume_ratio: Option<f64>,
    #[serde(rename = "f11", deserialize_with = "deserialize_f64_or_dash")]
    pub five_min_change: Option<f64>,
    #[serde(rename = "f12")]
    pub code: String,
    #[serde(rename = "f14")]
    pub name: String,
    #[serde(rename = "f15", deserialize_with = "deserialize_f64_or_dash")]
    pub highest: Option<f64>,
    #[serde(rename = "f16", deserialize_with = "deserialize_f64_or_dash")]
    pub lowest: Option<f64>,
    #[serde(rename = "f17", deserialize_with = "deserialize_f64_or_dash")]
    pub open: Option<f64>,
    #[serde(rename = "f18", deserialize_with = "deserialize_f64_or_dash")]
    pub prev_close: Option<f64>,
    #[serde(rename = "f20", deserialize_with = "deserialize_f64_or_dash")]
    pub market_cap: Option<f64>,
    #[serde(rename = "f21", deserialize_with = "deserialize_f64_or_dash")]
    pub float_market_cap: Option<f64>,
    #[serde(rename = "f22", deserialize_with = "deserialize_f64_or_dash")]
    pub rise_speed: Option<f64>,
    #[serde(rename = "f23", deserialize_with = "deserialize_f64_or_dash")]
    pub pb: Option<f64>,
    #[serde(rename = "f24", deserialize_with = "deserialize_f64_or_dash")]
    pub sixty_day_change: Option<f64>,
    #[serde(rename = "f25", deserialize_with = "deserialize_f64_or_dash")]
    pub ytd_change: Option<f64>,
    #[serde(rename = "f26", deserialize_with = "deserialize_f64_or_dash")]
    pub listing_date: Option<f64>,
    #[serde(rename = "f37", deserialize_with = "deserialize_f64_or_dash")]
    pub weighted_roe: Option<f64>,
    #[serde(rename = "f38", deserialize_with = "deserialize_f64_or_dash")]
    pub total_capital: Option<f64>,
    #[serde(rename = "f39", deserialize_with = "deserialize_f64_or_dash")]
    pub float_capital: Option<f64>,
    #[serde(rename = "f40", deserialize_with = "deserialize_f64_or_dash")]
    pub operating_income: Option<f64>,
    #[serde(rename = "f41", deserialize_with = "deserialize_f64_or_dash")]
    pub operating_income_yoy: Option<f64>,
    #[serde(rename = "f45", deserialize_with = "deserialize_f64_or_dash")]
    pub net_profit_attributable: Option<f64>,
    #[serde(rename = "f46", deserialize_with = "deserialize_f64_or_dash")]
    pub net_profit_attributable_yoy: Option<f64>,
    #[serde(rename = "f48", deserialize_with = "deserialize_f64_or_dash")]
    pub undistributed_profit_per_share: Option<f64>,
    #[serde(rename = "f49", deserialize_with = "deserialize_f64_or_dash")]
    pub gross_margin: Option<f64>,
    #[serde(rename = "f57", deserialize_with = "deserialize_f64_or_dash")]
    pub debt_asset_ratio: Option<f64>,
    #[serde(rename = "f61", deserialize_with = "deserialize_f64_or_dash")]
    pub reserve_per_share: Option<f64>,
    #[serde(rename = "f100")]
    pub industry: String,
    #[serde(rename = "f112", deserialize_with = "deserialize_f64_or_dash")]
    pub eps: Option<f64>,
    #[serde(rename = "f113", deserialize_with = "deserialize_f64_or_dash")]
    pub net_asset_per_share: Option<f64>,
    #[serde(rename = "f114", deserialize_with = "deserialize_f64_or_dash")]
    pub static_pe: Option<f64>,
    #[serde(rename = "f115", deserialize_with = "deserialize_f64_or_dash")]
    pub pe_ttm: Option<f64>,
    #[serde(rename = "f221", deserialize_with = "deserialize_f64_or_dash")]
    pub report_period: Option<f64>,
}

#[derive(Debug, Deserialize)]
#[allow(dead_code)]
pub struct DataJson {
    pub data: DataInner,
}

#[derive(Debug, Deserialize)]
#[allow(dead_code)]
pub struct DataInner {
    pub total: i32,
    pub diff: Vec<Stock>,
}

fn deserialize_kline<'de, D>(deserializer: D) -> Result<Kline, D::Error>
where
    D: serde::Deserializer<'de>,
{
    use serde::de::{self, Visitor};
    use std::fmt;

    struct KlineVisitor;

    impl<'de> Visitor<'de> for KlineVisitor {
        type Value = Kline;

        fn expecting(&self, formatter: &mut fmt::Formatter) -> fmt::Result {
            formatter.write_str("a comma-separated kline string")
        }

        fn visit_str<E>(self, value: &str) -> Result<Self::Value, E>
        where
            E: de::Error,
        {
            let parts: Vec<&str> = value.split(',').collect();

            if parts.len() != 11 {
                return Err(de::Error::custom(format!(
                    "Expected 11 fields, got {}",
                    parts.len()
                )));
            }

            let parse_f64 =
                |s: &str| -> Result<f64, E> { s.parse::<f64>().map_err(de::Error::custom) };

            Ok(Kline {
                date: parts[0].to_string(),
                open: parse_f64(parts[1])?,
                close: parse_f64(parts[2])?,
                high: parse_f64(parts[3])?,
                low: parse_f64(parts[4])?,
                volume: parse_f64(parts[5])?,
                turnover: parse_f64(parts[6])?,
                amplitude: parse_f64(parts[7])?,
                change_pct: parse_f64(parts[8])?,
                change_amt: parse_f64(parts[9])?,
                turnover_rate: parse_f64(parts[10])?,
            })
        }
    }

    deserializer.deserialize_str(KlineVisitor)
}

#[derive(Debug)]
#[allow(dead_code)]
pub struct Kline {
    pub date: String,
    pub open: f64,
    pub close: f64,
    pub high: f64,
    pub low: f64,
    pub volume: f64,
    pub turnover: f64,
    pub amplitude: f64,
    pub change_pct: f64,
    pub change_amt: f64,
    pub turnover_rate: f64,
}

impl<'de> Deserialize<'de> for Kline {
    fn deserialize<D>(deserializer: D) -> Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        deserialize_kline(deserializer)
    }
}

impl std::fmt::Display for Kline {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(
            f,
            "K线数据: \n\
             日期:       {}\n\
             开盘价:     {:.2}\n\
             收盘价:     {:.2}\n\
             最高价:     {:.2}\n\
             最低价:     {:.2}\n\
             成交量:     {:.2} 手\n\
             成交额:     {:.2} 元\n\
             振幅:       {:.2} %\n\
             涨跌幅:     {:.2} %\n\
             涨跌额:     {:.2} 元\n\
             换手率:     {:.2} %",
            self.date,
            self.open,
            self.close,
            self.high,
            self.low,
            self.volume,
            self.turnover,
            self.amplitude,
            self.change_pct,
            self.change_amt,
            self.turnover_rate
        )
    }
}

#[derive(Debug, Deserialize)]
#[allow(dead_code)]
pub struct StockZhAHistData {
    pub name: String,
    pub klines: Vec<Kline>,
}

#[derive(Debug, Deserialize)]
#[allow(dead_code)]
pub struct StockZhAHist {
    pub data: StockZhAHistData,
}
