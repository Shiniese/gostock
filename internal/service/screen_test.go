package service

import (
	"math"
	"testing"
)

func cand(macd, macds, rsi, close, vol5, vol float64, kdjk, kdjd, cci float64, ma20, bollub, bollLB float64) Candidate {
	return Candidate{
		Code: "000001",
		Date: "2026-01-02",
		Cur: IndicatorSnapshot{
			MACD: macd, MACDS: macds, RSI: rsi,
			KDJK: kdjk, KDJD: kdjd, CCI: cci,
			MA20: ma20, BOLLUB: bollub, BOLLLB: bollLB, VOL5: vol5,
		},
		Kline: KlineSnapshot{
			Close: close, Volume: vol, ChangePct: 1.0,
		},
	}
}

func withPrev(c Candidate, pmacd, pmacds, pkdjk, pkdjd, pcci float64) Candidate {
	c.Prev = &IndicatorSnapshot{
		MACD: pmacd, MACDS: pmacds,
		KDJK: pkdjk, KDJD: pkdjd,
		CCI:  pcci,
	}
	return c
}

func TestEmptyFilterMatchesAll(t *testing.T) {
	f := &ScreenFilter{}
	c := cand(0, 0, 50, 10, 100, 1000, 50, 50, 0, 10, 15, 5)
	if !f.Matches(&c) {
		t.Error("empty filter should match all")
	}
}

func TestRSIBelow(t *testing.T) {
	f := &ScreenFilter{RSIBelow: Float64Ptr(30)}
	c1 := cand(0, 0, 25, 10, 0, 0, 0, 0, 0, 0, 0, 0)
	if !f.Matches(&c1) {
		t.Error("RSI 25 < 30 should match")
	}
	c2 := cand(0, 0, 35, 10, 0, 0, 0, 0, 0, 0, 0, 0)
	if f.Matches(&c2) {
		t.Error("RSI 35 >= 30 should not match")
	}
}

func TestMACDGoldenCross(t *testing.T) {
	f := &ScreenFilter{MACDGoldenCross: true}
	c1 := cand(0.5, 0.3, 0, 10, 0, 0, 0, 0, 0, 0, 0, 0)
	c1 = withPrev(c1, 0.1, 0.2, 0, 0, 0)
	if !f.Matches(&c1) {
		t.Error("golden cross (prev macd<=macds, cur macd>macds) should match")
	}

	c2 := cand(0.1, 0.2, 0, 10, 0, 0, 0, 0, 0, 0, 0, 0)
	c2 = withPrev(c2, 0.1, 0.2, 0, 0, 0) // cur macd <= macds
	if f.Matches(&c2) {
		t.Error("no cross should not match")
	}

	c3 := cand(0.5, 0.3, 0, 10, 0, 0, 0, 0, 0, 0, 0, 0) // no prev
	if f.Matches(&c3) {
		t.Error("no prev should not match")
	}
}

func TestKDJGoldenCross(t *testing.T) {
	f := &ScreenFilter{KDJGoldenCross: true}
	c := cand(0, 0, 0, 10, 0, 0, 55, 45, 0, 0, 0, 0)
	c = withPrev(c, 0, 0, 40, 45, 0)
	if !f.Matches(&c) {
		t.Error("KDJ golden cross should match")
	}
}

func TestBOLLTouchUB(t *testing.T) {
	f := &ScreenFilter{BOLLTouchUB: true}
	c1 := cand(0, 0, 0, 12, 0, 0, 0, 0, 0, 0, 10, 0)
	if !f.Matches(&c1) {
		t.Error("close 12 >= boll_ub 10 should match")
	}
	c2 := cand(0, 0, 0, 8, 0, 0, 0, 0, 0, 0, 10, 0)
	if f.Matches(&c2) {
		t.Error("close 8 < boll_ub 10 should not match")
	}
}

func TestCloseAboveMA20(t *testing.T) {
	f := &ScreenFilter{CloseAboveMA20: true}
	c1 := cand(0, 0, 0, 15, 0, 0, 0, 0, 0, 10, 0, 0)
	if !f.Matches(&c1) {
		t.Error("close 15 > ma20 10 should match")
	}
	c2 := cand(0, 0, 0, 8, 0, 0, 0, 0, 0, 10, 0, 0)
	if f.Matches(&c2) {
		t.Error("close 8 < ma20 10 should not match")
	}
}

func TestMultipleConditions(t *testing.T) {
	f := &ScreenFilter{
		RSIBelow:   Float64Ptr(30),
		CloseAboveMA20: true,
	}
	c := cand(0, 0, 25, 15, 0, 0, 0, 0, 0, 10, 0, 0)
	if !f.Matches(&c) {
		t.Error("RSI below 30 AND close above MA20 should match")
	}

	// RSI meets but close doesn't
	c2 := cand(0, 0, 25, 8, 0, 0, 0, 0, 0, 10, 0, 0)
	if f.Matches(&c2) {
		t.Error("close 8 < ma20 should not match")
	}
}

func TestParseFilters(t *testing.T) {
	specs := []string{
		"rsi_below=30",
		"macd_golden_cross",
		"close_above_ma20",
		"cci_cross_above=100",
		"volume_ratio_above=1.5",
	}
	f := ParseFilters(specs)

	if f.RSIBelow == nil || *f.RSIBelow != 30 {
		t.Error("rsi_below should be 30")
	}
	if !f.MACDGoldenCross {
		t.Error("macd_golden_cross should be true")
	}
	if !f.CloseAboveMA20 {
		t.Error("close_above_ma20 should be true")
	}
	if f.CCICrossAbove == nil || *f.CCICrossAbove != 100 {
		t.Error("cci_cross_above should be 100")
	}
	if f.VolumeRatioAbove == nil || *f.VolumeRatioAbove != 1.5 {
		t.Error("volume_ratio_above should be 1.5")
	}
}

func TestScreen(t *testing.T) {
	candidates := []Candidate{
		cand(0, 0, 25, 10, 0, 0, 0, 0, 0, 0, 0, 0),
		cand(0, 0, 45, 10, 0, 0, 0, 0, 0, 0, 0, 0),
		cand(0, 0, 55, 10, 0, 0, 0, 0, 0, 0, 0, 0),
	}
	f := &ScreenFilter{RSIBelow: Float64Ptr(30)}
	result := Screen(candidates, f)
	if len(result) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result))
	}
	if result[0].Cur.RSI != 25 {
		t.Errorf("matched RSI should be 25, got %v", result[0].Cur.RSI)
	}
}

func TestCCICrossAbove(t *testing.T) {
	f := &ScreenFilter{CCICrossAbove: Float64Ptr(100)}
	c := cand(0, 0, 0, 10, 0, 0, 0, 0, 150, 0, 0, 0)
	c = withPrev(c, 0, 0, 0, 0, 50)
	if !f.Matches(&c) {
		t.Error("CCI crossing above 100 should match")
	}

	c2 := cand(0, 0, 0, 10, 0, 0, 0, 0, 150, 0, 0, 0)
	c2 = withPrev(c2, 0, 0, 0, 0, 150) // prev already above
	if f.Matches(&c2) {
		t.Error("CCI already above should not cross-match")
	}
}

func TestVolumeRatioAbove(t *testing.T) {
	f := &ScreenFilter{VolumeRatioAbove: Float64Ptr(2.0)}
	// VOL5=100, Volume=250 → 250/100 = 2.5 > 2.0 ✓
	c := cand(0, 0, 0, 10, 100, 250, 0, 0, 0, 0, 0, 0)
	if !f.Matches(&c) {
		t.Error("volume ratio 2.5 > 2.0 should match")
	}

	c2 := cand(0, 0, 0, 10, 100, 150, 0, 0, 0, 0, 0, 0) // ratio 1.5
	if f.Matches(&c2) {
		t.Error("volume ratio 1.5 < 2.0 should not match")
	}
}

func TestIsFiniteOrZero(t *testing.T) {
	if isFiniteOrZero(math.NaN()) != 0 {
		t.Error("NaN should become 0")
	}
	if isFiniteOrZero(math.Inf(1)) != 0 {
		t.Error("+Inf should become 0")
	}
	if isFiniteOrZero(42.5) != 42.5 {
		t.Error("42.5 should stay 42.5")
	}
}
