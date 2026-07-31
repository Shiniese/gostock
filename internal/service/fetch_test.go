package service

import (
	"testing"

	"github.com/Shiniese/GoStock/internal/crawler"
	"github.com/Shiniese/GoStock/internal/db"
)

func TestCrawlerKlineToRow(t *testing.T) {
	ck := crawler.Kline{
		Date: "2026-01-05", Open: 10.0, Close: 10.5,
		High: 11.0, Low: 9.8, Volume: 1000, Turnover: 10500,
		Amplitude: 2.0, ChangePct: 1.0, ChangeAmt: 0.1, TurnoverRate: 1.0,
	}

	row := CrawlerKlineToRow(&ck, "000001")
	if row.Code != "000001" {
		t.Errorf("Code = %q, want 000001", row.Code)
	}
	if row.Date != "2026-01-05" {
		t.Errorf("Date = %q, want 2026-01-05", row.Date)
	}
	if row.Open != 10.0 || row.Close != 10.5 {
		t.Errorf("price mismatch: open=%v close=%v", row.Open, row.Close)
	}
	if row.Volume != 1000 {
		t.Errorf("Volume = %v, want 1000", row.Volume)
	}
}

func TestKlineRowsFromCrawler(t *testing.T) {
	cklines := []crawler.Kline{
		{Date: "2026-01-01", Open: 10, Close: 10.5, High: 11, Low: 9, Volume: 1000, Turnover: 10000, Amplitude: 2, ChangePct: 1, ChangeAmt: 0.1, TurnoverRate: 1},
		{Date: "2026-01-02", Open: 10.5, Close: 11, High: 11.5, Low: 10, Volume: 1100, Turnover: 12000, Amplitude: 1.5, ChangePct: 2, ChangeAmt: 0.2, TurnoverRate: 1.1},
	}

	rows := KlineRowsFromCrawler("000001", cklines)
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0].Date != "2026-01-01" || rows[1].Date != "2026-01-02" {
		t.Error("dates mismatch")
	}
}

func TestFetchAndStoreBatch(t *testing.T) {
	database := setupCalcDB(t)
	period := db.Daily

	// Test with empty codes (should complete without error)
	err := FetchAndStoreBatch(database, []string{}, period, 5)
	if err != nil {
		t.Fatalf("FetchAndStoreBatch with empty codes: %v", err)
	}
}

func TestIsTradableAShare(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"600001", true}, // Shanghai main board
		{"601111", true},
		{"603000", true},
		{"605000", true},
		{"000001", true}, // Shenzhen main board
		{"001234", true},
		{"002001", true},  // SME
		{"300001", true},  // ChiNext
		{"301001", true},  // ChiNext
		{"688001", true},  // STAR
		{"900901", false}, // B share
		{"200001", false}, // B share
		{"400001", false}, // Three board
		{"000300", true},  // Prefix 000 is valid A-share prefix; index filtering by API
	}
	for _, tt := range tests {
		got := IsTradableAShare(tt.code)
		if got != tt.want {
			t.Errorf("IsTradableAShare(%q) = %v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestFilterStocks(t *testing.T) {
	stocks := []crawler.Stock{
		{Code: "600001", Name: "上证A"},
		{Code: "000001", Name: "深证A"},
		{Code: "300001", Name: "创业板"},
		{Code: "900901", Name: "B股"},
		{Code: "400001", Name: "三板"},
	}
	filtered := FilterTradableStocks(stocks)
	if len(filtered) != 3 {
		t.Fatalf("expected 3 tradable stocks, got %d", len(filtered))
	}
}
