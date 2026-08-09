package service

import (
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
)

func seedQueryData(t *testing.T) *db.Database {
	t.Helper()
	database := setupCalcDB(t)

	stockDAO := db.NewStockDAO(database.DB)
	err := stockDAO.BulkUpsert([]db.Stock{
		{Code: "000001", Name: "平安银行", Industry: "银行", Market: "深市主板"},
	})
	if err != nil {
		t.Fatalf("BulkUpsert stocks failed: %v", err)
	}

	klineDAO := db.NewKlineDAO(database.DB)
	err = klineDAO.BulkUpsert(db.Daily, []db.KlineRow{
		{Code: "000001", Date: "2026-08-05", Open: 12.0, Close: 12.3, High: 12.5, Low: 11.9, Volume: 1000, Turnover: 12300, ChangePct: 1.0, Amplitude: 2.0, ChangeAmt: 0.1, TurnoverRate: 0.5},
		{Code: "000001", Date: "2026-08-06", Open: 12.3, Close: 12.6, High: 12.8, Low: 12.2, Volume: 1100, Turnover: 13860, ChangePct: 2.4, Amplitude: 1.5, ChangeAmt: 0.3, TurnoverRate: 0.6},
		{Code: "000001", Date: "2026-08-07", Open: 12.6, Close: 12.9, High: 13.0, Low: 12.5, Volume: 1200, Turnover: 15480, ChangePct: 2.4, Amplitude: 1.4, ChangeAmt: 0.3, TurnoverRate: 0.7},
	})
	if err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	err = indDAO.BulkUpsert(db.Daily, []db.IndicatorRow{
		{Code: "000001", Date: "2026-08-05", RSI: 50, MACD: 0.1, BuyScore: 1, SellScore: 0, Advice: "持有"},
		{Code: "000001", Date: "2026-08-06", RSI: 55, MACD: 0.2, BuyScore: 2, SellScore: 0, Advice: "关注"},
		{Code: "000001", Date: "2026-08-07", RSI: 60, MACD: 0.3, BuyScore: 3, SellScore: 1, Advice: "买入"},
	})
	if err != nil {
		t.Fatalf("BulkUpsert indicators failed: %v", err)
	}

	return database
}

func TestGetStockSnapshot(t *testing.T) {
	database := seedQueryData(t)

	snap, err := GetStockSnapshot(database, "000001", db.Daily)
	if err != nil {
		t.Fatalf("GetStockSnapshot() failed: %v", err)
	}
	if snap == nil {
		t.Fatal("snapshot is nil")
	}
	if snap.Code != "000001" {
		t.Errorf("Code = %q, want 000001", snap.Code)
	}
	if snap.Name != "平安银行" {
		t.Errorf("Name = %q, want 平安银行", snap.Name)
	}
	if snap.Industry != "银行" {
		t.Errorf("Industry = %q, want 银行", snap.Industry)
	}
	if snap.Market != "深市主板" {
		t.Errorf("Market = %q, want 深市主板", snap.Market)
	}
	if snap.Date != "2026-08-07" {
		t.Errorf("Date = %q, want 2026-08-07", snap.Date)
	}
	if snap.Kline["close"] != 12.9 {
		t.Errorf("kline close = %v, want 12.9", snap.Kline["close"])
	}
	if snap.Indicators["rsi"] != 60.0 {
		t.Errorf("indicators rsi = %v, want 60", snap.Indicators["rsi"])
	}
	if snap.Indicators["macd"] != 0.3 {
		t.Errorf("indicators macd = %v, want 0.3", snap.Indicators["macd"])
	}
	if snap.Indicators["buy_score"] != float64(3) {
		t.Errorf("buy_score = %v, want 3", snap.Indicators["buy_score"])
	}
	if snap.Indicators["advice"] != "买入" {
		t.Errorf("advice = %v, want 买入", snap.Indicators["advice"])
	}
}

func TestGetStockSnapshotNoData(t *testing.T) {
	database := setupCalcDB(t)

	_, err := GetStockSnapshot(database, "999999", db.Daily)
	if err == nil {
		t.Error("expected error for code with no data")
	}
}

func TestGetKlineHistoryLimit(t *testing.T) {
	database := seedQueryData(t)

	hist, err := GetKlineHistory(database, "000001", db.Daily, "", "", 2, false, nil)
	if err != nil {
		t.Fatalf("GetKlineHistory() failed: %v", err)
	}
	if hist.Count != 2 {
		t.Errorf("Count = %d, want 2", hist.Count)
	}
	if len(hist.Rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(hist.Rows))
	}
	if hist.Rows[0]["date"] != "2026-08-06" {
		t.Errorf("first row date = %v, want 2026-08-06 (tail of series)", hist.Rows[0]["date"])
	}
	if hist.Rows[0]["close"] != 12.6 {
		t.Errorf("first row close = %v, want 12.6", hist.Rows[0]["close"])
	}
	if _, ok := hist.Rows[0]["macd"]; ok {
		t.Error("indicators should not be included when withIndicators is false")
	}
}

func TestGetKlineHistoryWithIndicators(t *testing.T) {
	database := seedQueryData(t)

	hist, err := GetKlineHistory(database, "000001", db.Daily, "", "", 0, true, nil)
	if err != nil {
		t.Fatalf("GetKlineHistory() failed: %v", err)
	}
	if hist.Count != 3 {
		t.Errorf("Count = %d, want 3", hist.Count)
	}
	last := hist.Rows[2]
	if last["macd"] != 0.3 {
		t.Errorf("last row macd = %v, want 0.3", last["macd"])
	}
	if last["rsi"] != 60.0 {
		t.Errorf("last row rsi = %v, want 60", last["rsi"])
	}
	if last["close"] != 12.9 {
		t.Errorf("last row close = %v, want 12.9", last["close"])
	}
}

func TestGetKlineHistoryRange(t *testing.T) {
	database := seedQueryData(t)

	hist, err := GetKlineHistory(database, "000001", db.Daily, "2026-08-06", "2026-08-06", 0, false, nil)
	if err != nil {
		t.Fatalf("GetKlineHistory() failed: %v", err)
	}
	if hist.Count != 1 {
		t.Errorf("Count = %d, want 1", hist.Count)
	}
	if hist.Rows[0]["date"] != "2026-08-06" {
		t.Errorf("row date = %v, want 2026-08-06", hist.Rows[0]["date"])
	}
}

func TestGetKlineHistoryFields(t *testing.T) {
	database := seedQueryData(t)

	hist, err := GetKlineHistory(database, "000001", db.Daily, "", "", 1, true, []string{"rsi", "macd"})
	if err != nil {
		t.Fatalf("GetKlineHistory() failed: %v", err)
	}
	row := hist.Rows[0]
	if row["rsi"] == nil {
		t.Error("rsi should be present")
	}
	if row["macd"] == nil {
		t.Error("macd should be present")
	}
	if _, ok := row["kdj_k"]; ok {
		t.Error("kdj_k should be filtered out")
	}
}

func TestScreenJSON(t *testing.T) {
	database := seedQueryData(t)

	klineDAO := db.NewKlineDAO(database.DB)
	err := klineDAO.BulkUpsert(db.Daily, []db.KlineRow{
		{Code: "000002", Date: "2026-08-07", Close: 5.0, Volume: 500, ChangePct: -3.0},
	})
	if err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}
	indDAO := db.NewIndicatorsDAO(database.DB)
	err = indDAO.BulkUpsert(db.Daily, []db.IndicatorRow{
		{Code: "000002", Date: "2026-08-07", RSI: 25, MACD: -0.5, CCI: -120, MA20: 5.5, BuyScore: 4, SellScore: 0, Advice: "买入"},
	})
	if err != nil {
		t.Fatalf("BulkUpsert indicators failed: %v", err)
	}

	result, err := ScreenJSON(database, db.Daily, []string{"rsi_below=30"}, "", 0, true)
	if err != nil {
		t.Fatalf("ScreenJSON() failed: %v", err)
	}
	if result.TotalScanned != 2 {
		t.Errorf("TotalScanned = %d, want 2", result.TotalScanned)
	}
	if result.Matched != 1 {
		t.Errorf("Matched = %d, want 1", result.Matched)
	}
	if len(result.Candidates) != 1 {
		t.Fatalf("got %d candidates, want 1", len(result.Candidates))
	}
	if result.Candidates[0].Code != "000002" {
		t.Errorf("candidate code = %q, want 000002", result.Candidates[0].Code)
	}
	if result.Candidates[0].RSI != 25 {
		t.Errorf("candidate RSI = %v, want 25", result.Candidates[0].RSI)
	}
	if result.Candidates[0].BuyScore != 4 {
		t.Errorf("candidate BuyScore = %d, want 4", result.Candidates[0].BuyScore)
	}
	if result.Candidates[0].Name != "" {
		t.Errorf("candidate Name = %q, want empty (not in stocks table)", result.Candidates[0].Name)
	}
}

func TestScreenJSONSortAndLimit(t *testing.T) {
	database := seedQueryData(t)

	klineDAO := db.NewKlineDAO(database.DB)
	err := klineDAO.BulkUpsert(db.Daily, []db.KlineRow{
		{Code: "000002", Date: "2026-08-07", Close: 5.0, Volume: 500, ChangePct: -3.0},
	})
	if err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}
	indDAO := db.NewIndicatorsDAO(database.DB)
	err = indDAO.BulkUpsert(db.Daily, []db.IndicatorRow{
		{Code: "000002", Date: "2026-08-07", RSI: 25, MACD: -0.5, BuyScore: 4, SellScore: 0, Advice: "买入"},
	})
	if err != nil {
		t.Fatalf("BulkUpsert indicators failed: %v", err)
	}

	result, err := ScreenJSON(database, db.Daily, []string{"rsi_below=80"}, "rsi", 1, false)
	if err != nil {
		t.Fatalf("ScreenJSON() failed: %v", err)
	}
	if result.Matched != 2 {
		t.Errorf("Matched = %d, want 2", result.Matched)
	}
	if len(result.Candidates) != 1 {
		t.Fatalf("got %d candidates, want 1 (limited)", len(result.Candidates))
	}
	if result.Candidates[0].Code != "000002" {
		t.Errorf("candidate code = %q, want 000002 (lowest RSI first)", result.Candidates[0].Code)
	}
}

func TestGetDBInfo(t *testing.T) {
	database := seedQueryData(t)

	info, err := GetDBInfo(database, nil)
	if err != nil {
		t.Fatalf("GetDBInfo() failed: %v", err)
	}
	if info.DBPath != "" {
		t.Errorf("DBPath = %q, want empty for in-memory db", info.DBPath)
	}
	if info.StocksCount != 1 {
		t.Errorf("StocksCount = %d, want 1", info.StocksCount)
	}
	p, ok := info.Periods["daily"]
	if !ok {
		t.Fatal("periods should include daily")
	}
	if p.KlineRows != 3 {
		t.Errorf("KlineRows = %d, want 3", p.KlineRows)
	}
	if p.IndicatorRows != 3 {
		t.Errorf("IndicatorRows = %d, want 3", p.IndicatorRows)
	}
	if p.StocksWithKline != 1 {
		t.Errorf("StocksWithKline = %d, want 1", p.StocksWithKline)
	}
	if p.StocksWithIndicators != 1 {
		t.Errorf("StocksWithIndicators = %d, want 1", p.StocksWithIndicators)
	}
	if p.LatestDate != "2026-08-07" {
		t.Errorf("LatestDate = %q, want 2026-08-07", p.LatestDate)
	}
	if len(info.Periods) != 3 {
		t.Errorf("got %d periods, want 3", len(info.Periods))
	}
}

func TestGetDBInfoWithPeriod(t *testing.T) {
	database := seedQueryData(t)

	period := db.Daily
	info, err := GetDBInfo(database, &period)
	if err != nil {
		t.Fatalf("GetDBInfo() failed: %v", err)
	}
	if len(info.Periods) != 1 {
		t.Fatalf("got %d periods, want 1", len(info.Periods))
	}
	if _, ok := info.Periods["daily"]; !ok {
		t.Error("expected daily period")
	}
}
