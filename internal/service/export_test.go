package service

import (
	"strings"
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/indicators"
	"github.com/toon-format/toon-go"
)

func TestWriteCSVNoIndicators(t *testing.T) {
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, nil),
		makeExportRow("000001", "2026-01-02", 10.5, 10.8, 11.2, 10.4, nil),
	}

	var buf strings.Builder
	err := WriteCSV(&buf, rows, false)
	if err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 data), got %d", len(lines))
	}

	// Check header
	if !strings.HasPrefix(lines[0], "code,date,open,close") {
		t.Errorf("unexpected header: %s", lines[0])
	}

	// Check data
	if !strings.Contains(lines[1], "000001") {
		t.Errorf("first row missing code: %s", lines[1])
	}
	if !strings.Contains(lines[2], "2026-01-02") {
		t.Errorf("second row missing date: %s", lines[2])
	}
}

func TestWriteCSVWithIndicators(t *testing.T) {
	ind := &indicators.IndicatorRowOut{
		MACD: 0.5, MACDS: 0.3, MACDH: 0.2,
		RSI: 60.0, KDJK: 50.0, KDJD: 45.0, KDJJ: 60.0,
		MA5: 10.0, MA10: 9.8, MA20: 9.5,
		BuyScore: 3, SellScore: 2, Advice: "持有",
	}
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, ind),
	}

	var buf strings.Builder
	err := WriteCSV(&buf, rows, true)
	if err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "macd") {
		t.Errorf("CSV should contain indicator headers, got: %s", output)
	}
	if !strings.Contains(output, "0.5") {
		t.Errorf("CSV should contain indicator values, got: %s", output)
	}
}

func TestWriteJSONNoIndicators(t *testing.T) {
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, nil),
	}

	var buf strings.Builder
	err := WriteJSON(&buf, rows, false)
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "000001") {
		t.Errorf("JSON should contain code, got: %s", output)
	}
	if !strings.Contains(output, "10.5") {
		t.Errorf("JSON should contain close price, got: %s", output)
	}
}

func TestWriteJSONWithIndicators(t *testing.T) {
	ind := &indicators.IndicatorRowOut{
		MACD: 0.5, RSI: 60, KDJK: 50, MA20: 9.5,
		BuyScore: 3, Advice: "持有",
	}
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, ind),
	}

	var buf strings.Builder
	err := WriteJSON(&buf, rows, true)
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "macd") || !strings.Contains(output, "0.5") {
		t.Errorf("JSON missing macd, got: %s", output)
	}
}

func TestWriteTOONNoIndicators(t *testing.T) {
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, nil),
		makeExportRow("000001", "2026-01-02", 10.5, 10.8, 11.2, 10.4, nil),
	}

	var buf strings.Builder
	err := WriteTOON(&buf, rows, false)
	if err != nil {
		t.Fatalf("WriteTOON failed: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"[#2]", "000001", "10.5", "2026-01-02"} {
		if !strings.Contains(output, want) {
			t.Errorf("TOON missing %q, got: %s", want, output)
		}
	}

	dec, err := toon.Decode([]byte(output))
	if err != nil {
		t.Fatalf("TOON output not parseable: %v\n%s", err, output)
	}
	if rows2, ok := dec.([]any); !ok || len(rows2) != 2 {
		t.Errorf("TOON should decode to 2 rows, got: %#v", dec)
	}
}

func TestWriteTOONWithIndicators(t *testing.T) {
	ind := &indicators.IndicatorRowOut{
		MACD: 0.5, RSI: 60, KDJK: 50, MA20: 9.5,
		BuyScore: 3, Advice: "持有",
	}
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, ind),
	}

	var buf strings.Builder
	err := WriteTOON(&buf, rows, true)
	if err != nil {
		t.Fatalf("WriteTOON failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "macd") || !strings.Contains(output, "0.5") {
		t.Errorf("TOON missing macd, got: %s", output)
	}
}

func TestFmtFloat(t *testing.T) {
	tests := []struct {
		input float64
		want  string
	}{
		{10.0, "10"},
		{10.5, "10.5000"},
		{10.1234, "10.1234"},
	}
	for _, tt := range tests {
		got := fmtFloat(tt.input)
		if got != tt.want {
			t.Errorf("fmtFloat(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func makeExportRow(code, date string, open, close, high, low float64, ind *indicators.IndicatorRowOut) ExportRow {
	return ExportRow{
		Kline: db.KlineRow{
			Code: code, Date: date,
			Open: open, Close: close, High: high, Low: low,
		},
		Indicator: ind,
	}
}
