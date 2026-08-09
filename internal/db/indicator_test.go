package db

import (
	"testing"
)

func TestIndicatorsBulkUpsert(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	rows := []IndicatorRow{
		{
			Code: "000001", Date: "2026-01-01",
			MACD: 0.5, MACDS: 0.3, MACDH: 0.2,
			RSI: 60.0, KDJK: 50.0, KDJD: 45.0, KDJJ: 60.0,
			MA5: 10.0, MA10: 9.8, MA20: 9.5,
			BuyScore: 3, SellScore: 2, Advice: "持有",
		},
		{
			Code: "000001", Date: "2026-01-02",
			MACD: 0.6, MACDS: 0.35, MACDH: 0.25,
			RSI: 65.0, KDJK: 55.0, KDJD: 48.0, KDJJ: 69.0,
			MA5: 10.5, MA10: 10.0, MA20: 9.6,
			BuyScore: 5, SellScore: 1, Advice: "买入",
		},
	}

	err := dao.BulkUpsert(Daily, rows)
	if err != nil {
		t.Fatalf("BulkUpsert() failed: %v", err)
	}

	row, err := dao.GetRow("000001", "2026-01-01", Daily)
	if err != nil {
		t.Fatalf("GetRow() failed: %v", err)
	}
	if row == nil {
		t.Fatal("GetRow() returned nil")
	}
	if row.MACD != 0.5 {
		t.Errorf("MACD = %v, want 0.5", row.MACD)
	}
	if row.RSI != 60.0 {
		t.Errorf("RSI = %v, want 60.0", row.RSI)
	}
	if row.Advice != "持有" {
		t.Errorf("Advice = %q, want 持有", row.Advice)
	}
	if row.BuyScore != 3 {
		t.Errorf("BuyScore = %d, want 3", row.BuyScore)
	}
}

func TestIndicatorsDistinctCodes(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	dao.BulkUpsert(Daily, []IndicatorRow{
		{Code: "000001", Date: "2026-01-01", RSI: 50},
		{Code: "000002", Date: "2026-01-01", RSI: 60},
		{Code: "000003", Date: "2026-01-01", RSI: 70},
	})

	codes, err := dao.DistinctCodes(Daily)
	if err != nil {
		t.Fatalf("DistinctCodes() failed: %v", err)
	}
	if len(codes) != 3 {
		t.Fatalf("got %d codes, want 3", len(codes))
	}
}

func TestIndicatorsGetLatestWithPrev(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	dao.BulkUpsert(Daily, []IndicatorRow{
		{Code: "000001", Date: "2026-01-01", MACD: 0.1, MACDS: 0.2},
		{Code: "000001", Date: "2026-01-02", MACD: 0.3, MACDS: 0.25},
		{Code: "000001", Date: "2026-01-03", MACD: 0.5, MACDS: 0.3},
	})

	cur, prev, err := dao.GetLatestWithPrev("000001", Daily)
	if err != nil {
		t.Fatalf("GetLatestWithPrev() failed: %v", err)
	}
	if cur == nil {
		t.Fatal("current row is nil")
	}
	if prev == nil {
		t.Fatal("previous row is nil")
	}
	if cur.MACD != 0.5 {
		t.Errorf("current MACD = %v, want 0.5", cur.MACD)
	}
	if prev.MACD != 0.3 {
		t.Errorf("prev MACD = %v, want 0.3", prev.MACD)
	}
}

func TestIndicatorsGetHistory(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	dao.BulkUpsert(Daily, []IndicatorRow{
		{Code: "000001", Date: "2026-01-01", RSI: 50, MACD: 0.1},
		{Code: "000001", Date: "2026-01-02", RSI: 55, MACD: 0.2},
		{Code: "000001", Date: "2026-01-03", RSI: 60, MACD: 0.3},
		{Code: "000002", Date: "2026-01-02", RSI: 70, MACD: 0.5},
	})

	rows, err := dao.GetHistory("000001", Daily, "", "")
	if err != nil {
		t.Fatalf("GetHistory() failed: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	if rows[0].Date != "2026-01-01" || rows[2].Date != "2026-01-03" {
		t.Errorf("rows not ordered by date ASC: %s .. %s", rows[0].Date, rows[2].Date)
	}

	rows, err = dao.GetHistory("000001", Daily, "2026-01-02", "2026-01-02")
	if err != nil {
		t.Fatalf("GetHistory() with range failed: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].RSI != 55 {
		t.Errorf("RSI = %v, want 55", rows[0].RSI)
	}
}

func TestIndicatorsGetLatestDateAll(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	date, err := dao.GetLatestDateAll(Daily)
	if err != nil {
		t.Fatalf("GetLatestDateAll() failed: %v", err)
	}
	if date != nil {
		t.Errorf("expected nil for empty table, got %v", date)
	}

	dao.BulkUpsert(Daily, []IndicatorRow{
		{Code: "000001", Date: "2026-01-01", RSI: 50},
		{Code: "000002", Date: "2026-01-05", RSI: 60},
		{Code: "000001", Date: "2026-01-03", RSI: 55},
	})

	date, err = dao.GetLatestDateAll(Daily)
	if err != nil {
		t.Fatalf("GetLatestDateAll() failed: %v", err)
	}
	if date == nil || *date != "2026-01-05" {
		t.Errorf("got %v, want 2026-01-05", date)
	}
}

func TestIndicatorGetMissing(t *testing.T) {
	db := setupDB(t)
	dao := NewIndicatorsDAO(db.DB)

	row, err := dao.GetRow("000001", "2026-01-01", Daily)
	if err != nil {
		t.Fatalf("GetRow() failed: %v", err)
	}
	if row != nil {
		t.Fatal("expected nil for missing row")
	}
}
