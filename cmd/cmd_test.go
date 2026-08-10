package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/toon-format/toon-go"
)

func runCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return stdout.String(), err
}

func cmdTestDB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")

	database, err := db.Open(path)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	if err := database.InitSchema(); err != nil {
		t.Fatalf("InitSchema() failed: %v", err)
	}

	stockDAO := db.NewStockDAO(database.DB)
	if err := stockDAO.BulkUpsert([]db.Stock{
		{Code: "000001", Name: "平安银行", Industry: "银行", Market: "深市主板"},
	}); err != nil {
		t.Fatalf("BulkUpsert stocks failed: %v", err)
	}

	klineDAO := db.NewKlineDAO(database.DB)
	if err := klineDAO.BulkUpsert(db.Daily, []db.KlineRow{
		{Code: "000001", Date: "2026-08-06", Open: 12.3, Close: 12.6, High: 12.8, Low: 12.2, Volume: 1100, Turnover: 13860, ChangePct: 2.4, Amplitude: 1.5, ChangeAmt: 0.3, TurnoverRate: 0.6},
		{Code: "000001", Date: "2026-08-07", Open: 12.6, Close: 12.9, High: 13.0, Low: 12.5, Volume: 1200, Turnover: 15480, ChangePct: 2.4, Amplitude: 1.4, ChangeAmt: 0.3, TurnoverRate: 0.7},
	}); err != nil {
		t.Fatalf("BulkUpsert klines failed: %v", err)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	if err := indDAO.BulkUpsert(db.Daily, []db.IndicatorRow{
		{Code: "000001", Date: "2026-08-06", RSI: 55, MACD: 0.2, BuyScore: 2, SellScore: 0, Advice: "关注"},
		{Code: "000001", Date: "2026-08-07", RSI: 28, MACD: 0.3, BuyScore: 4, SellScore: 0, Advice: "买入"},
	}); err != nil {
		t.Fatalf("BulkUpsert indicators failed: %v", err)
	}

	database.Close()
	return path
}

func TestQueryStockTOON(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "stock", "000001")
	if err != nil {
		t.Fatalf("query stock failed: %v (output: %s)", err, out)
	}

	dec, err := toon.Decode([]byte(out))
	if err != nil {
		t.Fatalf("stdout is not valid TOON: %v\n%s", err, out)
	}
	snap := dec.(map[string]any)
	if snap["code"] != "000001" {
		t.Errorf("code = %v, want 000001", snap["code"])
	}
	if snap["name"] != "平安银行" {
		t.Errorf("name = %v, want 平安银行", snap["name"])
	}
	if snap["date"] != "2026-08-07" {
		t.Errorf("date = %v, want 2026-08-07", snap["date"])
	}
}

func TestQueryStockNoData(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "stock", "999999")
	if err == nil {
		t.Fatal("expected error for stock with no data")
	}
	dec, err := toon.Decode([]byte(out))
	if err != nil {
		t.Fatalf("error output is not valid TOON: %v\n%s", err, out)
	}
	m := dec.(map[string]any)
	if m["error"] == nil {
		t.Errorf("error output should contain error field: %s", out)
	}
}

func TestQueryKlineTOON(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "kline", "000001", "--limit", "1")
	if err != nil {
		t.Fatalf("query kline failed: %v (output: %s)", err, out)
	}

	dec, err := toon.Decode([]byte(out))
	if err != nil {
		t.Fatalf("stdout is not valid TOON: %v\n%s", err, out)
	}
	hist := dec.(map[string]any)
	if hist["count"] != float64(1) {
		t.Errorf("count = %v, want 1", hist["count"])
	}
}

func TestQueryScreenTOON(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "screen", "--filter", "rsi_below=30")
	if err != nil {
		t.Fatalf("query screen failed: %v (output: %s)", err, out)
	}

	dec, err := toon.Decode([]byte(out))
	if err != nil {
		t.Fatalf("stdout is not valid TOON: %v\n%s", err, out)
	}
	result := dec.(map[string]any)
	if result["matched"] != float64(1) {
		t.Errorf("matched = %v, want 1", result["matched"])
	}
	if result["total_scanned"] != float64(1) {
		t.Errorf("total_scanned = %v, want 1", result["total_scanned"])
	}
}

func TestQueryInfoTOON(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "info")
	if err != nil {
		t.Fatalf("query info failed: %v (output: %s)", err, out)
	}

	dec, err := toon.Decode([]byte(out))
	if err != nil {
		t.Fatalf("stdout is not valid TOON: %v\n%s", err, out)
	}
	info := dec.(map[string]any)
	if info["stocks_count"] != float64(1) {
		t.Errorf("stocks_count = %v, want 1", info["stocks_count"])
	}
	if info["db_path"] != path {
		t.Errorf("db_path = %v, want %s", info["db_path"], path)
	}
}

func TestQueryFormatJSON(t *testing.T) {
	path := cmdTestDB(t)

	out, err := runCmd(t, "--db", path, "query", "stock", "000001", "--format", "json")
	if err != nil {
		t.Fatalf("query stock --format json failed: %v (output: %s)", err, out)
	}

	var snap map[string]interface{}
	if err := json.Unmarshal([]byte(out), &snap); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, out)
	}
	if snap["code"] != "000001" {
		t.Errorf("code = %v, want 000001", snap["code"])
	}
}

func TestSyncDailyIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")

	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.InitSchema(); err != nil {
		t.Fatal(err)
	}
	syncDAO := db.NewSyncLogDAO(database.DB)
	if err := syncDAO.Insert(&db.SyncLogEntry{Command: "sync daily", Target: "daily", Status: "success", Count: 0}); err != nil {
		t.Fatal(err)
	}
	database.Close()

	out, err := runCmd(t, "--db", path, "sync", "daily", "--quiet")
	if err != nil {
		t.Fatalf("sync daily (idempotent skip) failed: %v (output: %s)", err, out)
	}
}

func TestSyncHelpListsCommands(t *testing.T) {
	out, err := runCmd(t, "sync", "--help")
	if err != nil {
		t.Fatalf("sync --help failed: %v", err)
	}
	for _, name := range []string{"daily", "update", "calc", "list-stocks"} {
		if !bytes.Contains([]byte(out), []byte(name)) {
			t.Errorf("sync --help should mention %q", name)
		}
	}
}

func TestQueryHelpListsCommands(t *testing.T) {
	out, err := runCmd(t, "query", "--help")
	if err != nil {
		t.Fatalf("query --help failed: %v", err)
	}
	for _, name := range []string{"stock", "kline", "screen", "info"} {
		if !bytes.Contains([]byte(out), []byte(name)) {
			t.Errorf("query --help should mention %q", name)
		}
	}
}

func TestMain(m *testing.M) {
	// Reset cobra command state between runs is handled by SetArgs per call.
	os.Exit(m.Run())
}
