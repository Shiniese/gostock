package db

import (
	"testing"
)

func TestPeriodTableName(t *testing.T) {
	tests := []struct {
		period Period
		want   string
	}{
		{Daily, "kline_daily"},
		{Weekly, "kline_weekly"},
		{Monthly, "kline_monthly"},
	}
	for _, tt := range tests {
		if got := tt.period.KlineTable(); got != tt.want {
			t.Errorf("Period(%d).KlineTable() = %q, want %q", tt.period, got, tt.want)
		}
	}
}

func TestKlineBulkUpsert(t *testing.T) {
	db := setupDB(t)
	dao := NewKlineDAO(db.DB)

	rows := []KlineRow{
		{Code: "000001", Date: "2026-01-01", Open: 10.0, Close: 10.5, High: 11.0, Low: 9.8, Volume: 1000, Turnover: 10500, ChangePct: 1.0, Amplitude: 2.0, ChangeAmt: 0.1, TurnoverRate: 1.0},
		{Code: "000001", Date: "2026-01-02", Open: 10.5, Close: 10.8, High: 11.2, Low: 10.4, Volume: 1100, Turnover: 11880, ChangePct: 2.0, Amplitude: 1.5, ChangeAmt: 0.2, TurnoverRate: 1.1},
	}

	err := dao.BulkUpsert(Daily, rows)
	if err != nil {
		t.Fatalf("BulkUpsert() failed: %v", err)
	}

	klines, err := dao.GetKlines("000001", Daily, "", "")
	if err != nil {
		t.Fatalf("GetKlines() failed: %v", err)
	}
	if len(klines) != 2 {
		t.Fatalf("got %d klines, want 2", len(klines))
	}
	if klines[0].Close != 10.5 {
		t.Errorf("first close = %v, want 10.5", klines[0].Close)
	}
}

func TestKlineDistinctCodes(t *testing.T) {
	db := setupDB(t)
	dao := NewKlineDAO(db.DB)

	rows := []KlineRow{
		{Code: "000001", Date: "2026-01-01", Close: 10.0},
		{Code: "000002", Date: "2026-01-01", Close: 20.0},
		{Code: "000001", Date: "2026-01-02", Close: 11.0},
	}
	dao.BulkUpsert(Daily, rows)

	codes, err := dao.DistinctCodes(Daily)
	if err != nil {
		t.Fatalf("DistinctCodes() failed: %v", err)
	}
	if len(codes) != 2 {
		t.Fatalf("got %d codes, want 2: %v", len(codes), codes)
	}
}

func TestKlineCount(t *testing.T) {
	db := setupDB(t)
	dao := NewKlineDAO(db.DB)

	count, err := dao.Count(Daily, "")
	if err != nil {
		t.Fatalf("Count() failed: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}

	rows := []KlineRow{
		{Code: "000001", Date: "2026-01-01", Close: 10.0},
		{Code: "000001", Date: "2026-01-02", Close: 11.0},
		{Code: "000002", Date: "2026-01-01", Close: 20.0},
	}
	dao.BulkUpsert(Daily, rows)

	count, err = dao.Count(Daily, "")
	if err != nil {
		t.Fatalf("Count() failed: %v", err)
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}

	count, err = dao.Count(Daily, "000001")
	if err != nil {
		t.Fatalf("Count() with code failed: %v", err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
}

func TestKlineGetLatestDate(t *testing.T) {
	db := setupDB(t)
	dao := NewKlineDAO(db.DB)

	rows := []KlineRow{
		{Code: "000001", Date: "2026-01-01", Close: 10.0},
		{Code: "000001", Date: "2026-01-05", Close: 11.0},
		{Code: "000001", Date: "2026-01-03", Close: 12.0},
	}
	dao.BulkUpsert(Daily, rows)

	date, err := dao.GetLatestDate("000001", Daily)
	if err != nil {
		t.Fatalf("GetLatestDate() failed: %v", err)
	}
	if date == nil || *date != "2026-01-05" {
		t.Fatalf("got %v, want 2026-01-05", date)
	}
}

func TestKlineDateRangeFilter(t *testing.T) {
	db := setupDB(t)
	dao := NewKlineDAO(db.DB)

	rows := []KlineRow{
		{Code: "000001", Date: "2026-01-01", Close: 10.0},
		{Code: "000001", Date: "2026-01-02", Close: 11.0},
		{Code: "000001", Date: "2026-01-03", Close: 12.0},
	}
	dao.BulkUpsert(Daily, rows)

	klines, err := dao.GetKlines("000001", Daily, "2026-01-02", "2026-01-02")
	if err != nil {
		t.Fatalf("GetKlines() failed: %v", err)
	}
	if len(klines) != 1 {
		t.Fatalf("got %d klines, want 1", len(klines))
	}
	if klines[0].Close != 11.0 {
		t.Errorf("close = %v, want 11.0", klines[0].Close)
	}
}

func setupDB(t *testing.T) *Database {
	t.Helper()
	db, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	err = db.InitSchema()
	if err != nil {
		t.Fatal(err)
	}
	return db
}
