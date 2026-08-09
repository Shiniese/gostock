package service

import (
	"fmt"
	"io"
	"math"
)

// ScreenFilter represents all screening conditions (AND logic).
type ScreenFilter struct {
	RSIBelow         *float64
	RSIAbove         *float64
	MACDGoldenCross  bool
	MACDDeathCross   bool
	MACDHAbove       *float64
	MACDHBelow       *float64
	BOLLTouchUB      bool
	BOLLTouchLB      bool
	KDJGoldenCross   bool
	KDJDeathCross    bool
	CCICrossAbove    *float64
	CCICrossBelow    *float64
	CloseAboveMA20   bool
	CloseBelowMA20   bool
	VolumeRatioAbove *float64
	ChangePctAbove   *float64
	ChangePctBelow   *float64
}

type IndicatorSnapshot struct {
	MACD     float64
	MACDS    float64
	MACDH    float64
	KDJK     float64
	KDJD     float64
	KDJJ     float64
	RSI      float64
	CCI      float64
	BOLLUB   float64
	BOLLLB   float64
	MA20     float64
	VOL5     float64
	BuyScore int
}

type KlineSnapshot struct {
	Close     float64
	Volume    float64
	ChangePct float64
}

type Candidate struct {
	Code  string
	Date  string
	Cur   IndicatorSnapshot
	Prev  *IndicatorSnapshot
	Kline KlineSnapshot
}

// ParseFilters parses CLI filter strings into a ScreenFilter.
func ParseFilters(specs []string) ScreenFilter {
	var f ScreenFilter
	for _, spec := range specs {
		key, valStr := splitKeyValue(spec)
		setBool := func(b *bool) { *b = true }
		parseFloat := func() *float64 {
			if valStr == "" {
				return nil
			}
			var v float64
			if _, err := fmt.Sscanf(valStr, "%f", &v); err != nil {
				return nil
			}
			return &v
		}

		switch key {
		case "rsi_below":
			f.RSIBelow = parseFloat()
		case "rsi_above":
			f.RSIAbove = parseFloat()
		case "macd_golden_cross":
			setBool(&f.MACDGoldenCross)
		case "macd_death_cross":
			setBool(&f.MACDDeathCross)
		case "macdh_above":
			f.MACDHAbove = parseFloat()
		case "macdh_below":
			f.MACDHBelow = parseFloat()
		case "boll_touch_ub":
			setBool(&f.BOLLTouchUB)
		case "boll_touch_lb":
			setBool(&f.BOLLTouchLB)
		case "kdj_golden_cross":
			setBool(&f.KDJGoldenCross)
		case "kdj_death_cross":
			setBool(&f.KDJDeathCross)
		case "cci_cross_above":
			f.CCICrossAbove = parseFloat()
		case "cci_cross_below":
			f.CCICrossBelow = parseFloat()
		case "close_above_ma20":
			setBool(&f.CloseAboveMA20)
		case "close_below_ma20":
			setBool(&f.CloseBelowMA20)
		case "volume_ratio_above":
			f.VolumeRatioAbove = parseFloat()
		case "change_pct_above":
			f.ChangePctAbove = parseFloat()
		case "change_pct_below":
			f.ChangePctBelow = parseFloat()
		default:
			fmt.Fprintf(io.Discard, "Warning: unknown filter %q", key)
		}
	}
	return f
}

func splitKeyValue(spec string) (key, val string) {
	for i := 0; i < len(spec); i++ {
		if spec[i] == '=' {
			return spec[:i], spec[i+1:]
		}
	}
	return spec, ""
}

// Matches checks whether a candidate matches all set filter conditions.
func (f *ScreenFilter) Matches(c *Candidate) bool {
	cur := &c.Cur
	prev := c.Prev
	closePrice := c.Kline.Close
	vol := c.Kline.Volume

	if f.RSIBelow != nil {
		if !(cur.RSI < *f.RSIBelow) {
			return false
		}
	}
	if f.RSIAbove != nil {
		if !(cur.RSI > *f.RSIAbove) {
			return false
		}
	}
	if f.MACDGoldenCross {
		if prev == nil || !(prev.MACD <= prev.MACDS && cur.MACD > cur.MACDS) {
			return false
		}
	}
	if f.MACDDeathCross {
		if prev == nil || !(prev.MACD >= prev.MACDS && cur.MACD < cur.MACDS) {
			return false
		}
	}
	if f.MACDHAbove != nil {
		if !(cur.MACDH > *f.MACDHAbove) {
			return false
		}
	}
	if f.MACDHBelow != nil {
		if !(cur.MACDH < *f.MACDHBelow) {
			return false
		}
	}
	if f.BOLLTouchUB {
		if !(closePrice >= cur.BOLLUB) {
			return false
		}
	}
	if f.BOLLTouchLB {
		if !(closePrice <= cur.BOLLLB) {
			return false
		}
	}
	if f.KDJGoldenCross {
		if prev == nil || !(prev.KDJK <= prev.KDJD && cur.KDJK > cur.KDJD) {
			return false
		}
	}
	if f.KDJDeathCross {
		if prev == nil || !(prev.KDJK >= prev.KDJD && cur.KDJK < cur.KDJD) {
			return false
		}
	}
	if f.CCICrossAbove != nil {
		if prev == nil || !(prev.CCI <= *f.CCICrossAbove && cur.CCI > *f.CCICrossAbove) {
			return false
		}
	}
	if f.CCICrossBelow != nil {
		if prev == nil || !(prev.CCI >= *f.CCICrossBelow && cur.CCI < *f.CCICrossBelow) {
			return false
		}
	}
	if f.CloseAboveMA20 {
		if !(closePrice > cur.MA20) {
			return false
		}
	}
	if f.CloseBelowMA20 {
		if !(closePrice < cur.MA20) {
			return false
		}
	}
	if f.VolumeRatioAbove != nil {
		if !(cur.VOL5 > 0 && vol > cur.VOL5*(*f.VolumeRatioAbove)) {
			return false
		}
	}
	if f.ChangePctAbove != nil {
		if !(c.Kline.ChangePct > *f.ChangePctAbove) {
			return false
		}
	}
	if f.ChangePctBelow != nil {
		if !(c.Kline.ChangePct < *f.ChangePctBelow) {
			return false
		}
	}
	return true
}

// Screen filters candidates and returns matching ones.
func Screen(candidates []Candidate, filter *ScreenFilter) []Candidate {
	result := make([]Candidate, 0, len(candidates))
	for _, c := range candidates {
		if filter.Matches(&c) {
			result = append(result, c)
		}
	}
	return result
}

// Float64Ptr returns a pointer to the given float64 value.
func Float64Ptr(v float64) *float64 {
	return &v
}

func isFiniteOrZero(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
