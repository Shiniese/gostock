package service

import (
	"strings"
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/toon-format/toon-go"
)

func makeCandidate(code string, rsi, macd, close, vol float64) Candidate {
	return Candidate{
		Code: code,
		Date: "2026-01-02",
		Cur: &db.IndicatorRow{
			Code: code, Date: "2026-01-02",
			MACD: macd, RSI: rsi, CCI: 100, KDJK: 50, KDJD: 45,
			BOLLUB: 12, BOLLLB: 8, MA20: 10, VOL5: 1000,
		},
		Kline: &db.KlineRow{
			Code: code, Date: "2026-01-02",
			Close: close, Volume: vol, ChangePct: 1.5,
		},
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

func TestSortCandidatesAllIndicatorFields(t *testing.T) {
	mk := func(code string, ma5, obv, buyScore float64) Candidate {
		c := makeCandidate(code, 60, 1, 10, 1000)
		c.Cur.MA5 = ma5
		c.Cur.OBV = obv
		c.Cur.BuyScore = int(buyScore)
		return c
	}
	candidates := []Candidate{
		mk("000001", 10, 300, 3),
		mk("000002", 9, 100, 1),
		mk("000003", 11, 200, 2),
	}

	SortCandidates(candidates, "ma5")
	if candidates[0].Code != "000002" || candidates[2].Code != "000003" {
		t.Errorf("sort by ma5 failed: %s,%s,%s", candidates[0].Code, candidates[1].Code, candidates[2].Code)
	}

	SortCandidates(candidates, "obv")
	if candidates[0].Code != "000002" || candidates[2].Code != "000001" {
		t.Errorf("sort by obv failed: %s,%s,%s", candidates[0].Code, candidates[1].Code, candidates[2].Code)
	}

	SortCandidates(candidates, "buy_score")
	if candidates[0].Code != "000002" || candidates[2].Code != "000001" {
		t.Errorf("sort by buy_score failed: %s,%s,%s", candidates[0].Code, candidates[1].Code, candidates[2].Code)
	}
}

func TestWriteScreenCSV(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenCSV(&buf, candidates, nil); err != nil {
		t.Fatalf("WriteScreenCSV failed: %v", err)
	}

	output := buf.String()
	if !strings.HasPrefix(output, "code,date,open,close,high,low,volume,turnover,change_pct,amplitude,change_amt,turnover_rate") {
		t.Errorf("default header should be kline fields, got: %s", strings.SplitN(output, "\n", 2)[0])
	}
	if !strings.Contains(output, "000001") {
		t.Errorf("CSV should contain code, got: %s", output)
	}
}

func TestWriteScreenCSVCustomFields(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenCSV(&buf, candidates, []string{"rsi", "ma20", "obv"}); err != nil {
		t.Fatalf("WriteScreenCSV failed: %v", err)
	}

	output := buf.String()
	if !strings.HasPrefix(output, "code,date,rsi,ma20,obv") {
		t.Errorf("custom header should be code,date,rsi,ma20,obv, got: %s", strings.SplitN(output, "\n", 2)[0])
	}
}

func TestWriteScreenJSON(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenJSON(&buf, candidates, []string{"rsi", "macd"}); err != nil {
		t.Fatalf("WriteScreenJSON failed: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"000001", "\"rsi\": 60", "\"macd\": 1"} {
		if !strings.Contains(output, want) {
			t.Errorf("JSON missing %q, got: %s", want, output)
		}
	}
	if strings.Contains(output, "volume") {
		t.Errorf("JSON should not contain volume (custom fields), got: %s", output)
	}
}

func TestCandidateMapDefaultKlineFields(t *testing.T) {
	c := makeCandidate("000001", 60, 1, 10, 1000)
	m := candidateMap(&c, nil)
	for _, want := range []string{"code", "date", "open", "close", "high", "low", "volume", "turnover", "change_pct", "amplitude", "change_amt", "turnover_rate"} {
		if _, ok := m[want]; !ok {
			t.Errorf("default map missing kline field %q", want)
		}
	}
	for _, not := range []string{"rsi", "macd", "ma20", "obv"} {
		if _, ok := m[not]; ok {
			t.Errorf("default map should not contain indicator field %q", not)
		}
	}
}

func TestCandidateMapCustomFields(t *testing.T) {
	c := makeCandidate("000001", 60, 1, 10, 1000)
	m := candidateMap(&c, []string{"rsi", "ma20", "obv"})
	if m["rsi"] != 60.0 || m["ma20"] != 10.0 {
		t.Errorf("custom map values wrong: %+v", m)
	}
	if _, ok := m["obv"]; !ok {
		t.Error("custom map should include obv")
	}
	if _, ok := m["close"]; ok {
		t.Error("custom map should not include close (not requested)")
	}
	if _, ok := m["code"]; !ok {
		t.Error("code should always be included")
	}
}

func TestCandidateMapUnknownFieldSkipped(t *testing.T) {
	c := makeCandidate("000001", 60, 1, 10, 1000)
	m := candidateMap(&c, []string{"rsi", "nonexistent_field"})
	if _, ok := m["nonexistent_field"]; ok {
		t.Error("unknown field should be skipped")
	}
	if m["rsi"] != 60.0 {
		t.Error("known field should still be included")
	}
}

func TestWriteScreenTOON(t *testing.T) {
	candidates := []Candidate{
		makeCandidate("000001", 60, 1, 10, 1000),
	}

	var buf strings.Builder
	if err := WriteScreenTOON(&buf, candidates, []string{"rsi", "macd"}); err != nil {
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
	if err := WriteScreenTable(&buf, candidates, []string{"rsi", "ma20"}); err != nil {
		t.Fatalf("WriteScreenTable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "CODE") || !strings.Contains(output, "000001") {
		t.Errorf("table should contain header and code, got: %s", output)
	}
	if !strings.Contains(output, "RSI") || !strings.Contains(output, "MA20") {
		t.Errorf("table should contain custom field headers, got: %s", output)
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
