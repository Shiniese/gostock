package crawler

import (
	"fmt"
	"strconv"
	"strings"
)

type KlinePeriod int

const (
	KlinePeriodDaily KlinePeriod = iota
	KlinePeriodWeekly
	KlinePeriodMonthly
)

func (p KlinePeriod) Code() string {
	switch p {
	case KlinePeriodDaily:
		return "101"
	case KlinePeriodWeekly:
		return "102"
	case KlinePeriodMonthly:
		return "103"
	}
	return "101"
}

type AdjustType int

const (
	AdjustNone AdjustType = iota
	AdjustQfq
	AdjustHfq
)

func (a AdjustType) Code() string {
	switch a {
	case AdjustNone:
		return "0"
	case AdjustQfq:
		return "1"
	case AdjustHfq:
		return "2"
	}
	return "0"
}

// Secid returns the East Money secid for a stock symbol.
// Codes starting with '6' (Shanghai) use prefix "1.", others use "0.".
func Secid(symbol string) string {
	if strings.HasPrefix(symbol, "6") {
		return fmt.Sprintf("1.%s", symbol)
	}
	return fmt.Sprintf("0.%s", symbol)
}

// Kline represents a single K-line data point from East Money API.
// The API returns klines as comma-separated strings.
type Kline struct {
	Date         string
	Open         float64
	Close        float64
	High         float64
	Low          float64
	Volume       float64
	Turnover     float64
	Amplitude    float64
	ChangePct    float64
	ChangeAmt    float64
	TurnoverRate float64
}

// UnmarshalJSON implements json.Unmarshaler for the comma-separated kline string.
func (k *Kline) UnmarshalJSON(data []byte) error {
	s := string(data)
	// Remove surrounding quotes
	s = strings.Trim(s, "\"")

	parts := strings.Split(s, ",")
	if len(parts) != 11 {
		return fmt.Errorf("expected 11 fields in kline string, got %d: %s", len(parts), s)
	}

	var err error
	k.Date = parts[0]
	parse := func(idx int) (float64, error) {
		return strconv.ParseFloat(strings.TrimSpace(parts[idx]), 64)
	}
	if k.Open, err = parse(1); err != nil {
		return err
	}
	if k.Close, err = parse(2); err != nil {
		return err
	}
	if k.High, err = parse(3); err != nil {
		return err
	}
	if k.Low, err = parse(4); err != nil {
		return err
	}
	if k.Volume, err = parse(5); err != nil {
		return err
	}
	if k.Turnover, err = parse(6); err != nil {
		return err
	}
	if k.Amplitude, err = parse(7); err != nil {
		return err
	}
	if k.ChangePct, err = parse(8); err != nil {
		return err
	}
	if k.ChangeAmt, err = parse(9); err != nil {
		return err
	}
	if k.TurnoverRate, err = parse(10); err != nil {
		return err
	}
	return nil
}

// StockZhAHistData wraps the klines array in the API response.
type StockZhAHistData struct {
	Klines []Kline `json:"klines"`
}

// StockZhAHist is the top-level response from the K-line history API.
type StockZhAHist struct {
	Data StockZhAHistData `json:"data"`
}

// Stock represents a single stock in the market quote list.
type Stock struct {
	Code     string `json:"f12"`
	Name     string `json:"f14"`
	Industry string `json:"f100"`
}

// MarketFromCode derives the market name from a stock code prefix.
func MarketFromCode(code string) string {
	if len(code) < 3 {
		return ""
	}
	prefix := code[:3]
	switch prefix {
	case "600", "601", "603", "605":
		return "沪市主板"
	case "000", "001", "002":
		return "深市主板"
	case "300", "301":
		return "创业板"
	case "688":
		return "科创板"
	}
	if len(code) >= 2 {
		p2 := code[:2]
		switch p2 {
		case "60":
			return "沪市主板"
		case "00":
			return "深市主板"
		case "30":
			return "创业板"
		case "68":
			return "科创板"
		}
	}
	return ""
}

// MarketData stores the paginated stock list from the quote API.
type MarketData struct {
	Total int     `json:"total"`
	Diff  []Stock `json:"diff"`
}

// DataJson is the top-level response from the market quote API.
type DataJson struct {
	Data MarketData `json:"data"`
}
