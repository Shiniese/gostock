package expr

import (
	"math"
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
)

func buildTestEnv() *ScreenEnv {
	return BuildEnv(
		&db.IndicatorRow{
			RSI: 25, MA5: 11, MA10: 10, MACD: 0.5, MACDS: 0.3, MACDH: 0.2,
			VOL5: 1000, BuyScore: 80, Code: "000001", Date: "2026-01-02",
		},
		&db.IndicatorRow{
			RSI: 20, MA5: 9, MA10: 10, MACD: 0.1, MACDS: 0.2, MACDH: -0.1,
			Code: "000001", Date: "2026-01-01",
		},
		&db.KlineRow{
			Close: 12, Volume: 2000, ChangePct: 2.5,
			Code: "000001", Date: "2026-01-02",
		},
	)
}

func TestCompileSimpleThreshold(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("rsi < 30")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, err := engine.Eval(program, env)
	if err != nil {
		t.Fatalf("eval failed: %v", err)
	}
	if !ok {
		t.Error("RSI 25 < 30 should match")
	}

	env.RSI = 35
	ok, _ = engine.Eval(program, env)
	if ok {
		t.Error("RSI 35 >= 30 should not match")
	}
}

func TestCompileFieldCrossComparison(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("ma5 > ma10")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, _ := engine.Eval(program, env)
	if !ok {
		t.Error("MA5 11 > MA10 10 should match")
	}
	env.MA5 = 9
	ok, _ = engine.Eval(program, env)
	if ok {
		t.Error("MA5 9 < MA10 10 should not match")
	}
}

func TestCompileArithmetic(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("volume > vol5 * 1.5")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, _ := engine.Eval(program, env)
	if !ok {
		t.Error("2000 > 1000*1.5 should match")
	}
	env.Volume = 1200
	ok, _ = engine.Eval(program, env)
	if ok {
		t.Error("1200 < 1500 should not match")
	}
}

func TestCompileBooleanLogic(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("(rsi < 30 || rsi > 70) && close > ma5")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, _ := engine.Eval(program, env)
	if !ok {
		t.Error("(rsi 25 < 30 || ...) && close 12 > ma5 11 should match")
	}
	env.RSI = 50
	ok, _ = engine.Eval(program, env)
	if ok {
		t.Error("rsi 50 fails both branches, should not match")
	}
}

func TestCompileCrossUpFunction(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("cross_up(ma5, prev.ma5, ma10, prev.ma10)")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, _ := engine.Eval(program, env)
	if !ok {
		t.Error("prev 9<=10 && cur 11>10 golden cross should match")
	}

	env.MA5 = 9.5
	ok, _ = engine.Eval(program, env)
	if ok {
		t.Error("no golden cross should not match")
	}
}

func TestCompileCrossDownFunction(t *testing.T) {
	engine := NewEngine()
	program, err := engine.Compile("cross_down(macd, prev.macd, macd_signal, prev.macd_signal)")
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	env := buildTestEnv()
	ok, _ := engine.Eval(program, env)
	if ok {
		t.Error("MACD going up should not be death cross")
	}
	env.MACD = 0.15
	env.Prev.MACD = 0.25 // prev macd 0.25 >= prev signal 0.2
	env.Prev.MACDS = 0.2
	ok, _ = engine.Eval(program, env)
	if !ok {
		t.Error("MACD death cross should match")
	}
}

func TestCrossUpWithoutPrev(t *testing.T) {
	engine := NewEngine()
	program, _ := engine.Compile("cross_up(ma5, prev.ma5, ma10, prev.ma10)")
	env := BuildEnv(
		&db.IndicatorRow{RSI: 25, MA5: 11, MA10: 10, Code: "000001", Date: "2026-01-02"},
		nil,
		&db.KlineRow{Close: 12, Code: "000001", Date: "2026-01-02"},
	)
	ok, err := engine.Eval(program, env)
	if err != nil {
		t.Fatalf("eval failed: %v", err)
	}
	if ok {
		t.Error("cross_up without prev should be false")
	}
}

func TestCompileUnknownField(t *testing.T) {
	engine := NewEngine()
	_, err := engine.Compile("nonexistent_field > 5")
	if err == nil {
		t.Error("unknown field should fail to compile")
	}
}

func TestCompileNonBoolResult(t *testing.T) {
	engine := NewEngine()
	_, err := engine.Compile("rsi + 30")
	if err == nil {
		t.Error("non-bool expression should fail to compile")
	}
}

func TestCompileSyntaxError(t *testing.T) {
	engine := NewEngine()
	_, err := engine.Compile("rsi < ")
	if err == nil {
		t.Error("syntax error should fail to compile")
	}
}

func TestCompileCache(t *testing.T) {
	engine := NewEngine()
	p1, err := engine.Compile("rsi < 30")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := engine.Compile("rsi < 30")
	if err != nil {
		t.Fatal(err)
	}
	if p1 != p2 {
		t.Error("same expression should return cached program")
	}
}

func TestBuildEnvFieldMapping(t *testing.T) {
	cur := &db.IndicatorRow{
		Code: "000001", Date: "2026-01-02",
		MACD: 0.5, MACDS: 0.3, MACDH: 0.2,
		KDJK: 60, KDJD: 55, KDJJ: 70,
		RSI: 25, CCI: -80, MA5: 11, MA10: 10, MA20: 9,
		BuyScore: 80, SellScore: 20,
	}
	kline := &db.KlineRow{
		Code: "000001", Date: "2026-01-02",
		Open: 11.5, High: 12.5, Low: 11, Close: 12,
		Volume: 2000, Turnover: 24000000, ChangePct: 2.5, Amplitude: 12.5,
	}
	prev := &db.IndicatorRow{
		Code: "000001", Date: "2026-01-01",
		MACD: 0.1, MACDS: 0.2, RSI: 20, MA5: 9, MA10: 10,
	}
	env := BuildEnv(cur, prev, kline)
	if env.RSI != 25 || env.MA5 != 11 || env.Close != 12 || env.Volume != 2000 {
		t.Errorf("field mapping wrong: %+v", env)
	}
	if env.Prev == nil || env.Prev.RSI != 20 || env.Prev.MA5 != 9 {
		t.Errorf("prev mapping wrong: %+v", env.Prev)
	}
	if !env.HasPrev {
		t.Error("HasPrev should be true")
	}
	if env.BuyScore != 80 {
		t.Errorf("BuyScore wrong: %v", env.BuyScore)
	}
	if env.Date != "2026-01-02" {
		t.Errorf("Date wrong: %v", env.Date)
	}
}

func TestBuildEnvNoPrev(t *testing.T) {
	env := BuildEnv(
		&db.IndicatorRow{RSI: 25, Code: "000001", Date: "2026-01-02"},
		nil,
		&db.KlineRow{Close: 12, Code: "000001", Date: "2026-01-02"},
	)
	if env.HasPrev {
		t.Error("HasPrev should be false when no prev")
	}
	if env.Prev == nil {
		t.Error("Prev should be zero-value PrevEnv when no prev (so prev.field does not error)")
	}
	if env.Prev.MA5 != 0 {
		t.Errorf("zero-value prev MA5 should be 0, got %v", env.Prev.MA5)
	}
}

func TestBuildEnvNaNToZero(t *testing.T) {
	env := BuildEnv(
		&db.IndicatorRow{RSI: math.NaN(), Code: "000001", Date: "2026-01-02"},
		nil,
		&db.KlineRow{Code: "000001", Date: "2026-01-02"},
	)
	if env.RSI != 0 {
		t.Errorf("NaN should map to 0, got %v", env.RSI)
	}
}

func TestPrevManualCrossEquivalent(t *testing.T) {
	engine := NewEngine()
	p1, _ := engine.Compile("prev.ma5 <= prev.ma10 && ma5 > ma10")
	p2, _ := engine.Compile("cross_up(ma5, prev.ma5, ma10, prev.ma10)")
	env := buildTestEnv()
	ok1, _ := engine.Eval(p1, env)
	ok2, _ := engine.Eval(p2, env)
	if ok1 != ok2 {
		t.Errorf("manual cross (%v) should equal cross_up (%v)", ok1, ok2)
	}
}
