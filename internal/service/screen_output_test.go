package service

import (
	"strings"
	"testing"

	"github.com/toon-format/toon-go"
)

func makeCandidate(code string, rsi, macd, close, vol float64) Candidate {
	return Candidate{
		Code: code,
		Date: "2026-01-02",
		Cur: IndicatorSnapshot{
			MACD: macd, RSI: rsi, CCI: 100, KDJK: 50, KDJD: 45,
			BOLLUB: 12, BOLLLB: 8, MA20: 10, VOL5: 1000,
		},
		Kline: KlineSnapshot{Close: close, Volume: vol, ChangePct: 1.5},
	}
}

func TestSortCandidates(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
		makeCandidate("000002", 30, 2, 12, 2000),
		makeCandidate("000003", 45, 0.5, 11, 500),
	}

	SortCandidates(candidates, "rsi")
	want := []string{"000002", "000003", "000001"}
	for i, code := range want {
		if candidates[i].Code != code {
			t.Errorf("after sort by rsi, candidates[%d].Code = %s, want %s", i, candidates[i].Code, code)
		}
	}

	SortCandidates(candidates, "close")
	if candidates[0].Code != "000001" || candidates[2].Code != "000002" {
		t.Errorf("sort by close failed: %s,%s,%s", candidates[0].Code, candidates[1].Code, candidates[2].Code)
	}

	SortCandidates(candidates, "volume")
	if candidates[0].Code != "000003" || candidates[2].Code != "000002" {
		t.Errorf("sort by volume failed: %s,%s,%s", candidates[0].Code, candidates[1].Code, candidates[2].Code)
	}

	SortCandidates(candidates, "unknown_field")
	if candidates[0].Code != "000002" {
		t.Errorf("unknown field should fall back to rsi, got %s", candidates[0].Code)
	}
}

func TestWriteScreenCSV(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenCSV(&buf, candidates); err != nil {
		t.Fatalf("WriteScreenCSV failed: %v", err)
	}

	output := buf.String()
	if !strings.HasPrefix(output, "code,date,close,change_pct,volume,macd,macds,macdh,rsi") {
		t.Errorf("unexpected header: %s", strings.SplitN(output, "\n", 2)[0])
	}
	if !strings.Contains(output, "000001") {
		t.Errorf("CSV should contain code, got: %s", output)
	}
}

func TestWriteScreenJSON(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenJSON(&buf, candidates); err != nil {
		t.Fatalf("WriteScreenJSON failed: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"000001", "\"rsi\": 60", "\"macd\": 1"} {
		if !strings.Contains(output, want) {
			t.Errorf("JSON missing %q, got: %s", want, output)
		}
	}
}

func TestWriteScreenTOON(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenTOON(&buf, candidates); err != nil {
		t.Fatalf("WriteScreenTOON failed: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"[#1]", "000001", "60", "macd"} {
		if !strings.Contains(output, want) {
			t.Errorf("TOON missing %q, got: %s", want, output)
		}
	}

	dec, err := toon.Decode([]byte(output))
	if err != nil {
		t.Fatalf("TOON output not parseable: %v\n%s", err, output)
	}
	rows, ok := dec.([]any)
	if !ok || len(rows) != 1 {
		t.Errorf("TOON should decode to 1 row, got: %#v", dec)
	}
}

func TestWriteScreenTable(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenTable(&buf, candidates); err != nil {
		t.Fatalf("WriteScreenTable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "CODE") || !strings.Contains(output, "000001") {
		t.Errorf("table should contain header and code, got: %s", output)
	}
}

func TestWriteTable(t *testing.T) {
	rows := []ExportRow{
		makeExportRow("000001", "2026-01-01", 10.0, 10.5, 11.0, 9.8, nil),
	}

	var buf strings.Builder
	if err := WriteTable(&buf, rows, false); err != nil {
		t.Fatalf("WriteTable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "code") || !strings.Contains(output, "000001") {
		t.Errorf("table should contain header and code, got: %s", output)
	}
}
