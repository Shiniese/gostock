package internal

import (
	"fmt"
	"strconv"
)

type Kline struct {
	Code string `json:"股票代码" gorm:"column:code;type:varchar(32);not null;comment:股票代码"`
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

	IndicatorAdvice string `json:"indicator_advice" gorm:"column:indicator_advice;type:varchar(32);comment:指标建议"`
	BuyScore        int    `json:"buy_score" gorm:"column:buy_score;type:tinyint;comment:买入指数"`
	SellScore       int    `json:"sell_score" gorm:"column:sell_score;type:tinyint;comment:卖出指数"`

	StockIndicator *StockIndicator `json:"stock_indicator" gorm:"embedded"`
}

func (Kline) TableName() string {
	return "stocks_kline"
}

func (Kline) GetJsonFields() []string {
	return []string{
		"股票代码", "日期", "开盘价", "收盘价", "最高价", "最低价", "成交量", "成交额", "涨跌幅", "振幅", "涨跌额", "换手率", "指标建议", "买入指数", "卖出指数",
	}
}

func (k Kline) GetFieldValues() []any {
	return []any{
		k.Code, k.Date, k.Open, k.Close, k.High, k.Low, k.Volume, k.Turnover, k.ChangePct, k.Amplitude, k.ChangeAmt, k.TurnoverRate, k.IndicatorAdvice, k.BuyScore, k.SellScore,
	}
}

func (k Kline) GetFieldStringValues() []string {
	vs := []float64{
		k.Open, k.Close, k.High, k.Low, k.Volume, k.Turnover, k.ChangePct, k.Amplitude, k.ChangeAmt, k.TurnoverRate,
	}

	strs := make([]string, 0, 2+len(vs))
	strs = append(strs, k.Code, k.Date)

	for _, v := range vs {
		str := strconv.FormatFloat(v, 'f', 3, 64)
		strs = append(strs, str)
	}

	strs = append(strs, k.IndicatorAdvice)
	strs = append(strs, fmt.Sprint(k.BuyScore))
	strs = append(strs, fmt.Sprint(k.SellScore))

	return strs
}

func (k *Kline) ParseStringArr2Kline(record []string) (err error) {

	k.Code = record[0]
	k.Date = record[1]

	k.Open, err = strconv.ParseFloat(record[2], 64)
	k.Close, err = strconv.ParseFloat(record[3], 64)
	k.High, err = strconv.ParseFloat(record[4], 64)
	k.Low, err = strconv.ParseFloat(record[5], 64)
	k.Volume, err = strconv.ParseFloat(record[6], 64)
	k.Turnover, err = strconv.ParseFloat(record[7], 64)
	k.ChangePct, err = strconv.ParseFloat(record[8], 64)
	k.Amplitude, err = strconv.ParseFloat(record[9], 64)
	k.ChangeAmt, err = strconv.ParseFloat(record[10], 64)
	k.TurnoverRate, err = strconv.ParseFloat(record[11], 64)

	k.IndicatorAdvice = record[12]
	k.BuyScore, err = strconv.Atoi(record[13])
	k.SellScore, err = strconv.Atoi(record[14])

	return
}

type StockIndicator struct {
	Macd         float64 `json:"macd" gorm:"column:macd;type:decimal(12,4);comment:dif"`
	Macds        float64 `json:"macds" gorm:"column:macds;type:decimal(12,4);comment:macd"`
	Macdh        float64 `json:"macdh" gorm:"column:macdh;type:decimal(12,4);comment:histogram"`
	Kdjk         float64 `json:"kdjk" gorm:"column:kdjk;type:decimal(8,2);comment:kdjk"`
	Kdjd         float64 `json:"kdjd" gorm:"column:kdjd;type:decimal(8,2);comment:kdjd"`
	Kdjj         float64 `json:"kdjj" gorm:"column:kdjj;type:decimal(8,2);comment:kdjj"`
	BollUb       float64 `json:"boll_ub" gorm:"column:boll_ub;type:decimal(16,4);comment:boll上轨"`
	Boll         float64 `json:"boll" gorm:"column:boll;type:decimal(16,4);comment:boll"`
	BollLb       float64 `json:"boll_lb" gorm:"column:boll_lb;type:decimal(16,4);comment:boll下轨"`
	Trix         float64 `json:"trix" gorm:"column:trix;type:decimal(12,4);comment:trix"`
	Trix20Sma    float64 `json:"trix_20_sma" gorm:"column:trix_20_sma;type:decimal(12,4);comment:trma"`
	Tema         float64 `json:"tema" gorm:"column:tema;type:decimal(16,4);comment:tema"`
	Cr           float64 `json:"cr" gorm:"column:cr;type:decimal(12,2);comment:cr"`
	CrMa1        float64 `json:"cr-ma1" gorm:"column:cr_ma1;type:decimal(12,2);comment:cr-ma1"`
	CrMa2        float64 `json:"cr-ma2" gorm:"column:cr_ma2;type:decimal(12,2);comment:cr-ma2"`
	CrMa3        float64 `json:"cr-ma3" gorm:"column:cr_ma3;type:decimal(12,2);comment:cr-ma3"`
	Rsi          float64 `json:"rsi" gorm:"column:rsi;type:decimal(8,2);comment:rsi"`
	Rsi6         float64 `json:"rsi_6" gorm:"column:rsi_6;type:decimal(8,2);comment:rsi_6"`
	Rsi12        float64 `json:"rsi_12" gorm:"column:rsi_12;type:decimal(8,2);comment:rsi_12"`
	Rsi24        float64 `json:"rsi_24" gorm:"column:rsi_24;type:decimal(8,2);comment:rsi_24"`
	Vr           float64 `json:"vr" gorm:"column:vr;type:decimal(12,2);comment:vr"`
	Vr6Sma       float64 `json:"vr_6_sma" gorm:"column:vr_6_sma;type:decimal(12,2);comment:mavr"`
	Roc          float64 `json:"roc" gorm:"column:roc;type:decimal(12,4);comment:roc"`
	Rocma        float64 `json:"rocma" gorm:"column:rocma;type:decimal(12,4);comment:rocma"`
	Rocema       float64 `json:"rocema" gorm:"column:rocema;type:decimal(12,4);comment:rocema"`
	Pdi          float64 `json:"pdi" gorm:"column:pdi;type:decimal(8,2);comment:pdi"`
	Mdi          float64 `json:"mdi" gorm:"column:mdi;type:decimal(8,2);comment:mdi"`
	Dx           float64 `json:"dx" gorm:"column:dx;type:decimal(8,2);comment:dx"`
	Adx          float64 `json:"adx" gorm:"column:adx;type:decimal(8,2);comment:adx"`
	Adxr         float64 `json:"adxr" gorm:"column:adxr;type:decimal(8,2);comment:adxr"`
	Wr6          float64 `json:"wr_6" gorm:"column:wr_6;type:decimal(8,2);comment:wr_6"`
	Wr10         float64 `json:"wr_10" gorm:"column:wr_10;type:decimal(8,2);comment:wr_10"`
	Wr14         float64 `json:"wr_14" gorm:"column:wr_14;type:decimal(8,2);comment:wr_14"`
	Cci          float64 `json:"cci" gorm:"column:cci;type:decimal(12,2);comment:cci"`
	Cci84        float64 `json:"cci_84" gorm:"column:cci_84;type:decimal(12,2);comment:cci_84"`
	Tr           float64 `json:"tr" gorm:"column:tr;type:decimal(16,4);comment:tr"`
	Atr          float64 `json:"atr" gorm:"column:atr;type:decimal(12,4);comment:atr"`
	Dma          float64 `json:"dma" gorm:"column:dma;type:decimal(16,4);comment:dma"`
	Dma10Sma     float64 `json:"dma_10_sma" gorm:"column:dma_10_sma;type:decimal(16,4);comment:ama"`
	Obv          float64 `json:"obv" gorm:"column:obv;type:decimal(20,4);comment:obv"`
	Sar          float64 `json:"sar" gorm:"column:sar;type:decimal(16,4);comment:sar"`
	Psy          float64 `json:"psy" gorm:"column:psy;type:decimal(8,2);comment:psy"`
	Psyma        float64 `json:"psyma" gorm:"column:psyma;type:decimal(8,2);comment:psyma"`
	Br           float64 `json:"br" gorm:"column:br;type:decimal(12,2);comment:br"`
	Ar           float64 `json:"ar" gorm:"column:ar;type:decimal(12,2);comment:ar"`
	Emv          float64 `json:"emv" gorm:"column:emv;type:decimal(12,4);comment:emv"`
	Emva         float64 `json:"emva" gorm:"column:emva;type:decimal(12,4);comment:emva"`
	Bias         float64 `json:"bias" gorm:"column:bias;type:decimal(12,2);comment:bias"`
	Bias12       float64 `json:"bias_12" gorm:"column:bias_12;type:decimal(12,2);comment:bias(12)"`
	Bias24       float64 `json:"bias_24" gorm:"column:bias_24;type:decimal(12,2);comment:bias(24)"`
	Mfi          float64 `json:"mfi" gorm:"column:mfi;type:decimal(8,2);comment:mfi"`
	Mfisma       float64 `json:"mfisma" gorm:"column:mfisma;type:decimal(8,2);comment:mfisma"`
	Vwma         float64 `json:"vwma" gorm:"column:vwma;type:decimal(16,4);comment:vwma"`
	Mvwma        float64 `json:"mvwma" gorm:"column:mvwma;type:decimal(16,4);comment:mvwma"`
	Ppo          float64 `json:"ppo" gorm:"column:ppo;type:decimal(12,4);comment:ppo"`
	Ppos         float64 `json:"ppos" gorm:"column:ppos;type:decimal(12,4);comment:ppos"`
	Ppoh         float64 `json:"ppoh" gorm:"column:ppoh;type:decimal(12,4);comment:ppoh"`
	Wt1          float64 `json:"wt1" gorm:"column:wt1;type:decimal(12,2);comment:wt1"`
	Wt2          float64 `json:"wt2" gorm:"column:wt2;type:decimal(12,2);comment:wt2"`
	SupertrendUb float64 `json:"supertrend_ub" gorm:"column:supertrend_ub;type:decimal(16,4);comment:supertrend_ub"`
	Supertrend   float64 `json:"supertrend" gorm:"column:supertrend;type:decimal(16,4);comment:supertrend"`
	SupertrendLb float64 `json:"supertrend_lb" gorm:"column:supertrend_lb;type:decimal(16,4);comment:supertrend_lb"`
	Dpo          float64 `json:"dpo" gorm:"column:dpo;type:decimal(12,4);comment:dpo"`
	Madpo        float64 `json:"madpo" gorm:"column:madpo;type:decimal(12,4);comment:madpo"`
	Vhf          float64 `json:"vhf" gorm:"column:vhf;type:decimal(12,4);comment:vhf"`
	Rvi          float64 `json:"rvi" gorm:"column:rvi;type:decimal(8,2);comment:rvi"`
	Rvis         float64 `json:"rvis" gorm:"column:rvis;type:decimal(8,2);comment:rvis"`
	Fi           float64 `json:"fi" gorm:"column:fi;type:decimal(20,4);comment:fi"`
	Force2       float64 `json:"force_2" gorm:"column:force_2;type:decimal(20,4);comment:force_2"`
	Force13      float64 `json:"force_13" gorm:"column:force_13;type:decimal(20,4);comment:force_13"`
	EneUe        float64 `json:"ene_ue" gorm:"column:ene_ue;type:decimal(16,4);comment:ene上轨"`
	Ene          float64 `json:"ene" gorm:"column:ene;type:decimal(16,4);comment:ene"`
	EneLe        float64 `json:"ene_le" gorm:"column:ene_le;type:decimal(16,4);comment:ene下轨"`
	Vol5         float64 `json:"vol5" gorm:"column:vol5;type:decimal(20,4);comment:vol5"`
	Vol10        float64 `json:"vol10" gorm:"column:vol10;type:decimal(20,4);comment:vol10"`
	Ma20         float64 `json:"ma20" gorm:"column:ma20;type:decimal(16,4);comment:ma20"`
	Ma200        float64 `json:"ma200" gorm:"column:ma200;type:decimal(16,4);comment:ma200"`
	StochrsiK    float64 `json:"stochrsi_k" gorm:"column:stochrsi_k;type:decimal(8,2);comment:stochrsi_k"`
	StochrsiD    float64 `json:"stochrsi_d" gorm:"column:stochrsi_d;type:decimal(8,2);comment:stochrsi_d"`
}

func (StockIndicator) GetJsonFields() []string {
	return []string{
		"macd", "macds", "macdh", "kdjk", "kdjd", "kdjj", "boll_ub", "boll", "boll_lb", "trix", "trix_20_sma", "tema", "cr", "cr-ma1", "cr-ma2", "cr-ma3", "rsi", "rsi_6", "rsi_12", "rsi_24", "vr", "vr_6_sma", "roc", "rocma", "rocema", "pdi", "mdi", "dx", "adx", "adxr", "wr_6", "wr_10", "wr_14", "cci", "cci_84", "tr", "atr", "dma", "dma_10_sma", "obv", "sar", "psy", "psyma", "br", "ar", "emv", "emva", "bias", "bias_12", "bias_24", "mfi", "mfisma", "vwma", "mvwma", "ppo", "ppos", "ppoh", "wt1", "wt2", "supertrend_ub", "supertrend", "supertrend_lb", "dpo", "madpo", "vhf", "rvi", "rvis", "fi", "force_2", "force_13", "ene_ue", "ene", "ene_le", "vol5", "vol10", "ma20", "ma200", "stochrsi_k", "stochrsi_d",
	}
}

func (s StockIndicator) GetFieldValues() []float64 {
	return []float64{
		s.Macd, s.Macds, s.Macdh, s.Kdjk, s.Kdjd, s.Kdjj, s.BollUb, s.Boll, s.BollLb, s.Trix, s.Trix20Sma, s.Tema, s.Cr, s.CrMa1, s.CrMa2, s.CrMa3, s.Rsi, s.Rsi6, s.Rsi12, s.Rsi24, s.Vr, s.Vr6Sma, s.Roc, s.Rocma, s.Rocema, s.Pdi, s.Mdi, s.Dx, s.Adx, s.Adxr, s.Wr6, s.Wr10, s.Wr14, s.Cci, s.Cci84, s.Tr, s.Atr, s.Dma, s.Dma10Sma, s.Obv, s.Sar, s.Psy, s.Psyma, s.Br, s.Ar, s.Emv, s.Emva, s.Bias, s.Bias12, s.Bias24, s.Mfi, s.Mfisma, s.Vwma, s.Mvwma, s.Ppo, s.Ppos, s.Ppoh, s.Wt1, s.Wt2, s.SupertrendUb, s.Supertrend, s.SupertrendLb, s.Dpo, s.Madpo, s.Vhf, s.Rvi, s.Rvis, s.Fi, s.Force2, s.Force13, s.EneUe, s.Ene, s.EneLe, s.Vol5, s.Vol10, s.Ma20, s.Ma200, s.StochrsiK, s.StochrsiD,
	}
}

func (s StockIndicator) GetFieldStringValues() []string {
	vs := []float64{
		s.Macd, s.Macds, s.Macdh, s.Kdjk, s.Kdjd, s.Kdjj, s.BollUb, s.Boll, s.BollLb, s.Trix, s.Trix20Sma, s.Tema, s.Cr, s.CrMa1, s.CrMa2, s.CrMa3, s.Rsi, s.Rsi6, s.Rsi12, s.Rsi24, s.Vr, s.Vr6Sma, s.Roc, s.Rocma, s.Rocema, s.Pdi, s.Mdi, s.Dx, s.Adx, s.Adxr, s.Wr6, s.Wr10, s.Wr14, s.Cci, s.Cci84, s.Tr, s.Atr, s.Dma, s.Dma10Sma, s.Obv, s.Sar, s.Psy, s.Psyma, s.Br, s.Ar, s.Emv, s.Emva, s.Bias, s.Bias12, s.Bias24, s.Mfi, s.Mfisma, s.Vwma, s.Mvwma, s.Ppo, s.Ppos, s.Ppoh, s.Wt1, s.Wt2, s.SupertrendUb, s.Supertrend, s.SupertrendLb, s.Dpo, s.Madpo, s.Vhf, s.Rvi, s.Rvis, s.Fi, s.Force2, s.Force13, s.EneUe, s.Ene, s.EneLe, s.Vol5, s.Vol10, s.Ma20, s.Ma200, s.StochrsiK, s.StochrsiD,
	}

	strs := make([]string, 0, len(vs))
	for _, v := range vs {
		str := strconv.FormatFloat(v, 'f', 3, 64)
		strs = append(strs, str)
	}
	return strs
}
