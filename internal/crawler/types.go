package crawler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type NullableFloat64 float64

type Stock struct {
	LatestPrice                 NullableFloat64 `json:"f2" gorm:"column:latest_price;type:decimal(10,3);comment:最新价"`
	ChangePercent               NullableFloat64 `json:"f3" gorm:"column:change_percent;type:decimal(8,2);comment:涨跌幅(%)"`
	ChangeAmount                NullableFloat64 `json:"f4" gorm:"column:change_amount;type:decimal(10,3);comment:涨跌额"`
	Volume                      NullableFloat64 `json:"f5" gorm:"column:volume;type:bigint;comment:成交量(手)"`
	Turnover                    NullableFloat64 `json:"f6" gorm:"column:turnover;type:decimal(20,2);comment:成交额(元)"`
	Amplitude                   NullableFloat64 `json:"f7" gorm:"column:amplitude;type:decimal(8,2);comment:振幅(%)"`
	TurnoverRate                NullableFloat64 `json:"f8" gorm:"column:turnover_rate;type:decimal(8,2);comment:换手率(%)"`
	DynamicPE                   NullableFloat64 `json:"f9" gorm:"column:dynamic_pe;type:decimal(12,2);comment:动态市盈率"`
	VolumeRatio                 NullableFloat64 `json:"f10" gorm:"column:volume_ratio;type:decimal(8,2);comment:量比"`
	FiveMinChange               NullableFloat64 `json:"f11" gorm:"column:five_min_change;type:decimal(8,2);comment:5分钟涨跌幅(%)"`
	Code                        string          `json:"f12" gorm:"column:code;type:varchar(16);primaryKey;comment:股票代码"`
	Name                        string          `json:"f14" gorm:"column:name;type:varchar(32);not null;index;comment:股票名称"`
	Highest                     NullableFloat64 `json:"f15" gorm:"column:highest;type:decimal(10,3);comment:最高价"`
	Lowest                      NullableFloat64 `json:"f16" gorm:"column:lowest;type:decimal(10,3);comment:最低价"`
	Open                        NullableFloat64 `json:"f17" gorm:"column:open;type:decimal(10,3);comment:开盘价"`
	PrevClose                   NullableFloat64 `json:"f18" gorm:"column:prev_close;type:decimal(10,3);comment:昨收价"`
	MarketCap                   NullableFloat64 `json:"f20" gorm:"column:market_cap;type:decimal(20,2);comment:总市值(元)"`
	FloatMarketCap              NullableFloat64 `json:"f21" gorm:"column:float_market_cap;type:decimal(20,2);comment:流通市值(元)"`
	RiseSpeed                   NullableFloat64 `json:"f22" gorm:"column:rise_speed;type:decimal(8,2);comment:涨速(%)"`
	PB                          NullableFloat64 `json:"f23" gorm:"column:pb;type:decimal(12,2);comment:市净率"`
	SixtyDayChange              NullableFloat64 `json:"f24" gorm:"column:sixty_day_change;type:decimal(8,2);comment:60日涨跌幅(%)"`
	YTDChange                   NullableFloat64 `json:"f25" gorm:"column:ytd_change;type:decimal(8,2);comment:年初至今涨跌幅(%)"`
	ListingDate                 NullableFloat64 `json:"f26" gorm:"column:listing_date;type:date;comment:上市日期"`
	WeightedROE                 NullableFloat64 `json:"f37" gorm:"column:weighted_roe;type:decimal(8,2);comment:加权净资产收益率(%)"`
	TotalCapital                NullableFloat64 `json:"f38" gorm:"column:total_capital;type:bigint;comment:总股本(股)"`
	FloatCapital                NullableFloat64 `json:"f39" gorm:"column:float_capital;type:bigint;comment:流通股本(股)"`
	OperatingIncome             NullableFloat64 `json:"f40" gorm:"column:operating_income;type:decimal(20,2);comment:营业收入(元)"`
	OperatingIncomeYOY          NullableFloat64 `json:"f41" gorm:"column:operating_income_yoy;type:decimal(8,2);comment:营业收入同比增长率(%)"`
	NetProfitAttributable       NullableFloat64 `json:"f45" gorm:"column:net_profit_attributable;type:decimal(20,2);comment:归属净利润(元)"`
	NetProfitAttributableYOY    NullableFloat64 `json:"f46" gorm:"column:net_profit_attributable_yoy;type:decimal(8,2);comment:归属净利润同比增长率(%)"`
	UndistributedProfitPerShare NullableFloat64 `json:"f48" gorm:"column:undistributed_profit_per_share;type:decimal(10,3);comment:每股未分配利润(元)"`
	GrossMargin                 NullableFloat64 `json:"f49" gorm:"column:gross_margin;type:decimal(8,2);comment:毛利率(%)"`
	DebtAssetRatio              NullableFloat64 `json:"f57" gorm:"column:debt_asset_ratio;type:decimal(8,2);comment:资产负债率(%)"`
	ReservePerShare             NullableFloat64 `json:"f61" gorm:"column:reserve_per_share;type:decimal(10,3);comment:每股公积金(元)"`
	Industry                    string          `json:"f100" gorm:"column:industry;type:varchar(64);index;comment:所属行业"`
	EPS                         NullableFloat64 `json:"f112" gorm:"column:eps;type:decimal(10,3);comment:每股收益(元)"`
	NetAssetPerShare            NullableFloat64 `json:"f113" gorm:"column:net_asset_per_share;type:decimal(10,3);comment:每股净资产(元)"`
	StaticPE                    NullableFloat64 `json:"f114" gorm:"column:static_pe;type:decimal(12,2);comment:静态市盈率"`
	PE_TTM                      NullableFloat64 `json:"f115" gorm:"column:pe_ttm;type:decimal(12,2);comment:市盈率TTM"`
	ReportPeriod                NullableFloat64 `json:"f221" gorm:"column:report_period;type:date;comment:财报报告期"`
}

type DataJson struct {
	Data struct {
		Total  int     `json:"total"`
		Stocks []Stock `json:"diff"`
	} `json:"data"`
}

func (nf *NullableFloat64) UnmarshalJSON(data []byte) error {
	var f float64
	if err := json.Unmarshal(data, &f); err == nil {
		*nf = NullableFloat64(f)
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	if s == "-" {
		*nf = 0
		return nil
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("invalid float value: %q", s)
	}
	*nf = NullableFloat64(f)
	return nil
}

type StockZhAHist struct {
	Data struct {
		Name   string  `json:"name"`
		Klines []Kline `json:"klines"`
	} `json:"data"`
}

type Kline struct {
	Date string `json:"日期" gorm:"column:date;type:varchar(32);not null;comment:交易日期"`

	Open      float64 `json:"开盘价" gorm:"column:open;type:decimal(16,4);not null;comment:开盘价"`
	Close     float64 `json:"收盘价" gorm:"column:close;type:decimal(16,4);not null;comment:收盘价"`
	High      float64 `json:"最高价" gorm:"column:high;type:decimal(16,4);not null;comment:最高价"`
	Low       float64 `json:"最低价" gorm:"column:low;type:decimal(16,4);not null;comment:最低价"`
	Volume    float64 `json:"成交量" gorm:"column:volume;type:bigint;not null;comment:成交量"`
	Turnover  float64 `json:"成交额" gorm:"column:turnover;type:decimal(20,4);not null;comment:成交额"`
	ChangePct float64 `json:"涨跌幅" gorm:"column:change_pct;type:decimal(8,4);comment:涨跌幅"`

	Amplitude    float64 `json:"振幅" gorm:"column:amplitude;type:decimal(8,4);comment:振幅"`
	ChangeAmt    float64 `json:"涨跌额" gorm:"column:change_amt;type:decimal(16,4);comment:涨跌额"`
	TurnoverRate float64 `json:"换手率" gorm:"column:turnover_rate;type:decimal(8,4);comment:换手率"`
}

func (k Kline) String() string {
	return fmt.Sprintf(
		"K线数据: \n"+
			"  日期:       %s\n"+
			"  开盘价:     %.2f\n"+
			"  收盘价:     %.2f\n"+
			"  最高价:     %.2f\n"+
			"  最低价:     %.2f\n"+
			"  成交量:     %.2f 手\n"+
			"  成交额:     %.2f 元\n"+
			"  振幅:       %.2f %%\n"+
			"  涨跌幅:     %.2f %%\n"+
			"  涨跌额:     %.2f 元\n"+
			"  换手率:     %.2f %%",
		k.Date,
		k.Open,
		k.Close,
		k.High,
		k.Low,
		k.Volume,
		k.Turnover,
		k.Amplitude,
		k.ChangePct,
		k.ChangeAmt,
		k.TurnoverRate,
	)
}

func (k *Kline) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	parts := strings.Split(str, ",")

	if len(parts) != 11 {
		return nil
	}

	k.Date = parts[0]
	k.Open, _ = strconv.ParseFloat(parts[1], 64)
	k.Close, _ = strconv.ParseFloat(parts[2], 64)
	k.High, _ = strconv.ParseFloat(parts[3], 64)
	k.Low, _ = strconv.ParseFloat(parts[4], 64)
	k.Volume, _ = strconv.ParseFloat(parts[5], 64)
	k.Turnover, _ = strconv.ParseFloat(parts[6], 64)
	k.Amplitude, _ = strconv.ParseFloat(parts[7], 64)
	k.ChangePct, _ = strconv.ParseFloat(parts[8], 64)
	k.ChangeAmt, _ = strconv.ParseFloat(parts[9], 64)
	k.TurnoverRate, _ = strconv.ParseFloat(parts[10], 64)

	return nil
}
