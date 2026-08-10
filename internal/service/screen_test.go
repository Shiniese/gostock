package service

import (
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
	sexpr "github.com/Shiniese/GoStock/internal/service/expr"
)

func candRow(rsi, ma5, ma10, close, volume, vol5 float64) Candidate {
	return Candidate{
		Code: "000001",
		Date: "2026-01-02",
		Cur: &db.IndicatorRow{
			Code: "000001", Date: "2026-01-02",
			RSI: rsi, MA5: ma5, MA10: ma10, VOL5: vol5,
		},
		Kline: &db.KlineRow{
			Code: "000001", Date: "2026-01-02",
			Close: close, Volume: volume, ChangePct: 1.0,
		},
	}
}

func candWithPrev(c Candidate, pmacd, pmacds, pma5, pma10, prsi float64) Candidate {
	c.Prev = &db.IndicatorRow{
		Code: c.Code, Date: "2026-01-01",
		MACD: pmacd, MACDS: pmacds, MA5: pma5, MA10: pma10, RSI: prsi,
	}
	return c
}

func evalExpr(t *testing.T, engine *sexpr.Engine, exprStr string, c *Candidate) bool {
	t.Helper()
	program, err := engine.Compile(exprStr)
	if err != nil {
		t.Fatalf("compile %q: %v", exprStr, err)
	}
	env := sexpr.BuildEnv(c.Cur, c.Prev, c.Kline)
	ok, err := engine.Eval(program, env)
	if err != nil {
		t.Fatalf("eval %q: %v", exprStr, err)
	}
	return ok
}

func TestScreenByExprRSIBelow(t *testing.T) {
	engine := sexpr.NewEngine()
	candidates := []Candidate{
		candRow(25, 0, 0, 10, 0, 0),
		candRow(45, 0, 0, 10, 0, 0),
	}
	program, err := engine.Compile("rsi < 30")
	if err != nil {
		t.Fatal(err)
	}
	result, err := ScreenByExpr(candidates, program, engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result))
	}
	if result[0].Cur.RSI != 25 {
		t.Errorf("matched RSI should be 25, got %v", result[0].Cur.RSI)
	}
}

func TestScreenByExprFieldCross(t *testing.T) {
	engine := sexpr.NewEngine()
	program, err := engine.Compile("ma5 > ma10")
	if err != nil {
		t.Fatal(err)
	}
	candidates := []Candidate{
		candRow(0, 11, 10, 0, 0, 0),
		candRow(0, 9, 10, 0, 0, 0),
	}
	result, err := ScreenByExpr(candidates, program, engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result))
	}
}

func TestScreenByExprGoldenCrossManual(t *testing.T) {
	engine := sexpr.NewEngine()
	c := candRow(0, 11, 10, 0, 0, 0)
	c = candWithPrev(c, 0, 0, 9, 10, 0)
	if !evalExpr(t, engine, "prev.ma5 <= prev.ma10 && ma5 > ma10", &c) {
		t.Error("golden cross should match")
	}
	c2 := candRow(0, 9.5, 10, 0, 0, 0)
	c2 = candWithPrev(c2, 0, 0, 9, 10, 0)
	if evalExpr(t, engine, "prev.ma5 <= prev.ma10 && ma5 > ma10", &c2) {
		t.Error("no cross should not match")
	}
}

func TestScreenByExprCrossUpFunction(t *testing.T) {
	engine := sexpr.NewEngine()
	c := candRow(0, 11, 10, 0, 0, 0)
	c = candWithPrev(c, 0, 0, 9, 10, 0)
	if !evalExpr(t, engine, "cross_up(ma5, prev.ma5, ma10, prev.ma10)", &c) {
		t.Error("cross_up golden cross should match")
	}
}

func TestScreenByExprBooleanLogic(t *testing.T) {
	engine := sexpr.NewEngine()
	program, err := engine.Compile("(rsi < 30 || rsi > 70) && close > 5")
	if err != nil {
		t.Fatal(err)
	}
	candidates := []Candidate{
		candRow(25, 0, 0, 10, 0, 0),
		candRow(75, 0, 0, 10, 0, 0),
		candRow(50, 0, 0, 10, 0, 0),
		candRow(25, 0, 0, 3, 0, 0),
	}
	result, err := ScreenByExpr(candidates, program, engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(result))
	}
}

func TestScreenByExprInvalidExpression(t *testing.T) {
	engine := sexpr.NewEngine()
	_, err := engine.Compile("nonexistent > 5")
	if err == nil {
		t.Error("unknown field should fail compile")
	}
}

func TestScreenByExprEmptyExpressionMatchesAll(t *testing.T) {
	engine := sexpr.NewEngine()
	program, err := engine.Compile("true")
	if err != nil {
		t.Fatal(err)
	}
	candidates := []Candidate{
		candRow(25, 0, 0, 10, 0, 0),
		candRow(45, 0, 0, 10, 0, 0),
	}
	result, err := ScreenByExpr(candidates, program, engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(result))
	}
}

func TestScreenByExprVolumeRatio(t *testing.T) {
	engine := sexpr.NewEngine()
	c := candRow(0, 0, 0, 10, 250, 100)
	if !evalExpr(t, engine, "volume > vol5 * 2", &c) {
		t.Error("volume 250 > vol5 100 * 2 should match")
	}
	c2 := candRow(0, 0, 0, 10, 150, 100)
	if evalExpr(t, engine, "volume > vol5 * 2", &c2) {
		t.Error("volume 150 < 200 should not match")
	}
}

func TestScreenByExprNaNHandling(t *testing.T) {
	engine := sexpr.NewEngine()
	program, err := engine.Compile("rsi < 30")
	if err != nil {
		t.Fatal(err)
	}
	c := Candidate{
		Code: "000001", Date: "2026-01-02",
		Cur:   &db.IndicatorRow{Code: "000001", Date: "2026-01-02", RSI: 25},
		Kline: &db.KlineRow{Code: "000001", Date: "2026-01-02", Close: 10},
	}
	result, err := ScreenByExpr([]Candidate{c}, program, engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result))
	}
}
