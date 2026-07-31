package crawler

import (
	"encoding/json"
	"testing"
)

func TestKlinePeriodCode(t *testing.T) {
	tests := []struct {
		p    KlinePeriod
		want string
	}{
		{KlinePeriodDaily, "101"},
		{KlinePeriodWeekly, "102"},
		{KlinePeriodMonthly, "103"},
	}
	for _, tt := range tests {
		if got := tt.p.Code(); got != tt.want {
			t.Errorf("KlinePeriod(%d).Code() = %q, want %q", tt.p, got, tt.want)
		}
	}
}

func TestAdjustTypeCode(t *testing.T) {
	tests := []struct {
		a    AdjustType
		want string
	}{
		{AdjustNone, "0"},
		{AdjustQfq, "1"},
		{AdjustHfq, "2"},
	}
	for _, tt := range tests {
		if got := tt.a.Code(); got != tt.want {
			t.Errorf("AdjustType(%d).Code() = %q, want %q", tt.a, got, tt.want)
		}
	}
}

func TestKlineUnmarshal(t *testing.T) {
	// Simulates the East Money API klines format: comma-separated values
	raw := `{
		"data": {
			"klines": [
				"2026-01-02,10.0,10.5,11.0,9.8,1000,10500,2.0,1.0,0.1,1.0",
				"2026-01-03,10.5,10.8,11.2,10.4,1100,11880,1.5,2.0,0.2,1.1"
			]
		}
	}`

	var resp StockZhAHist
	err := json.Unmarshal([]byte(raw), &resp)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	klines := resp.Data.Klines
	if len(klines) != 2 {
		t.Fatalf("got %d klines, want 2", len(klines))
	}

	k := klines[0]
	if k.Date != "2026-01-02" {
		t.Errorf("Date = %q, want 2026-01-02", k.Date)
	}
	if k.Open != 10.0 {
		t.Errorf("Open = %v, want 10.0", k.Open)
	}
	if k.Close != 10.5 {
		t.Errorf("Close = %v, want 10.5", k.Close)
	}
	if k.Volume != 1000 {
		t.Errorf("Volume = %v, want 1000", k.Volume)
	}

	k2 := klines[1]
	if k2.Date != "2026-01-03" {
		t.Errorf("Date = %q, want 2026-01-03", k2.Date)
	}
	if k2.Close != 10.8 {
		t.Errorf("Close = %v, want 10.8", k2.Close)
	}
}

func TestStockSecid(t *testing.T) {
	tests := []struct {
		symbol string
		want   string
	}{
		{"600001", "1.600001"},
		{"601111", "1.601111"},
		{"000001", "0.000001"},
		{"002001", "0.002001"},
		{"300001", "0.300001"},
	}
	for _, tt := range tests {
		if got := Secid(tt.symbol); got != tt.want {
			t.Errorf("Secid(%q) = %q, want %q", tt.symbol, got, tt.want)
		}
	}
}

func TestMarketDataUnmarshal(t *testing.T) {
	raw := `{
		"data": {
			"total": 2,
			"diff": [
				{"f12":"000001","f14":"平安银行"},
				{"f12":"600001","f14":"中信证券"}
			]
		}
	}`

	var resp DataJson
	err := json.Unmarshal([]byte(raw), &resp)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if resp.Data.Total != 2 {
		t.Errorf("Total = %d, want 2", resp.Data.Total)
	}
	if len(resp.Data.Diff) != 2 {
		t.Fatalf("got %d stocks, want 2", len(resp.Data.Diff))
	}
	if resp.Data.Diff[0].Code != "000001" {
		t.Errorf("Code = %q, want 000001", resp.Data.Diff[0].Code)
	}
	if resp.Data.Diff[0].Name != "平安银行" {
		t.Errorf("Name = %q, want 平安银行", resp.Data.Diff[0].Name)
	}
}
