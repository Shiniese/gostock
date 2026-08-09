package service

import (
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
)

func TestComputeAndStore(t *testing.T) {
	database := setupCalcDB(t)
	period := db.Daily
	code := "000001"

	// Insert klines
	klineDAO := db.NewKlineDAO(database.DB)
	klines := makeKlineRows(code, 60)
	err := klineDAO.BulkUpsert(period, klines)
	if err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}

	// Compute and store indicators (full overwrite mode)
	err = CalculateAll(database, period, []string{code}, 5)
	if err != nil {
		t.Fatalf("CalculateAll failed: %v", err)
	}

	// Verify indicators were stored
	indDAO := db.NewIndicatorsDAO(database.DB)
	codes, err := indDAO.DistinctCodes(period)
	if err != nil {
		t.Fatalf("DistinctCodes failed: %v", err)
	}
	if len(codes) != 1 || codes[0] != code {
		t.Fatalf("expected codes [%s], got %v", code, codes)
	}

	count, err := indDAO.Count(period, code)
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if count != int64(len(klines)) {
		t.Fatalf("expected %d indicator rows, got %d", len(klines), count)
	}

	// Verify last row has computed values
	row, err := indDAO.GetRow(code, klines[len(klines)-1].Date, period)
	if err != nil {
		t.Fatalf("GetRow failed: %v", err)
	}
	if row == nil {
		t.Fatal("expected non-nil row")
	}
	if row.Advice == "" {
		t.Error("Advice should not be empty")
	}
}

func TestCalculateAll(t *testing.T) {
	database := setupCalcDB(t)
	period := db.Daily

	// Insert klines for 2 stocks
	klineDAO := db.NewKlineDAO(database.DB)
	klineDAO.BulkUpsert(period, makeKlineRows("000001", 60))
	klineDAO.BulkUpsert(period, makeKlineRows("000002", 30))

	err := CalculateAll(database, period, []string{"000001", "000002"}, 5)
	if err != nil {
		t.Fatalf("CalculateAll failed: %v", err)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	count1, _ := indDAO.Count(period, "000001")
	count2, _ := indDAO.Count(period, "000002")

	if count1 != 60 {
		t.Errorf("stock 1: expected 60 rows, got %d", count1)
	}
	if count2 != 30 {
		t.Errorf("stock 2: expected 30 rows, got %d", count2)
	}
}

// TestCalculateAllOverwritesExisting verifies recalculation overwrites
// previously stored indicator rows (full overwrite, no incremental mode).
func TestCalculateAllOverwritesExisting(t *testing.T) {
	database := setupCalcDB(t)
	period := db.Daily
	code := "000001"

	klineDAO := db.NewKlineDAO(database.DB)
	klines := makeKlineRows(code, 60)
	err := klineDAO.BulkUpsert(period, klines)
	if err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	err = indDAO.BulkUpsert(period, []db.IndicatorRow{
		{Code: code, Date: "2026-01-02", RSI: 1, MACD: 999},
	})
	if err != nil {
		t.Fatalf("BulkUpsert stale indicators failed: %v", err)
	}

	err = CalculateAll(database, period, []string{code}, 5)
	if err != nil {
		t.Fatalf("CalculateAll failed: %v", err)
	}

	row, err := indDAO.GetRow(code, "2026-01-02", period)
	if err != nil {
		t.Fatalf("GetRow failed: %v", err)
	}
	if row == nil {
		t.Fatal("expected row to exist")
	}
	if row.RSI == 1 || row.MACD == 999 {
		t.Errorf("stale values not overwritten: RSI=%v MACD=%v", row.RSI, row.MACD)
	}

	count, err := indDAO.Count(period, code)
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if count != int64(len(klines)) {
		t.Errorf("expected %d indicator rows, got %d", len(klines), count)
	}
}

func setupCalcDB(t *testing.T) *db.Database {
	t.Helper()
	database, err := db.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	if err := database.InitSchema(); err != nil {
		t.Fatal(err)
	}
	return database
}

func makeKlineRows(code string, n int) []db.KlineRow {
	rows := make([]db.KlineRow, n)
	base := 10.0
	for i := 0; i < n; i++ {
		close_ := base + float64(i)*0.1
		rows[i] = db.KlineRow{
			Code:   code,
			Date:   calcDateStr(i),
			Open:   close_ - 0.1,
			Close:  close_,
			High:   close_ + 0.2,
			Low:    close_ - 0.2,
			Volume: 1000 + float64(i)*10,
		}
	}
	return rows
}

func calcDateStr(offset int) string {
	day := 1 + offset
	if day < 10 {
		return "2026-01-0" + string(rune('0'+day))
	}
	return "2026-01-" + string(rune('0'+day/10)) + string(rune('0'+day%10))
}
