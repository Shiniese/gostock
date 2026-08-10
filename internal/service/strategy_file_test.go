package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Shiniese/GoStock/internal/db"
)

func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	return path
}

func strategyFileTestDB(t *testing.T) *db.Database {
	t.Helper()
	return setupCalcDB(t)
}

func TestImportYAML(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.yaml", `
strategies:
  - name: RSI超卖
    description: RSI低于30
    expr: rsi < 30
  - name: MA金叉
    description: MA5上穿MA10
    expr: cross_up(ma5, prev.ma5, ma10, prev.ma10)
`)
	created, updated, err := ImportStrategiesFromFile(database, path)
	if err != nil {
		t.Fatalf("ImportStrategiesFromFile failed: %v", err)
	}
	if created != 2 || updated != 0 {
		t.Errorf("created=%d updated=%d, want 2/0", created, updated)
	}

	dao := db.NewStrategyDAO(database.DB)
	s, err := dao.Get("RSI超卖")
	if err != nil || s == nil {
		t.Fatalf("Get RSI超卖 failed: %v", err)
	}
	if s.FilterExpr != "rsi < 30" {
		t.Errorf("FilterExpr = %q, want rsi < 30", s.FilterExpr)
	}
	if s.Description != "RSI低于30" {
		t.Errorf("Description = %q, want RSI低于30", s.Description)
	}
}

func TestImportTOML(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.toml", `
[[strategies]]
name = "RSI超卖"
description = "RSI低于30"
expr = "rsi < 30"
`)
	created, _, err := ImportStrategiesFromFile(database, path)
	if err != nil {
		t.Fatalf("ImportStrategiesFromFile failed: %v", err)
	}
	if created != 1 {
		t.Errorf("created = %d, want 1", created)
	}
}

func TestImportJSON(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.json", `{"strategies": [{"name": "RSI超卖", "description": "RSI低于30", "expr": "rsi < 30"}]}`)
	created, _, err := ImportStrategiesFromFile(database, path)
	if err != nil {
		t.Fatalf("ImportStrategiesFromFile failed: %v", err)
	}
	if created != 1 {
		t.Errorf("created = %d, want 1", created)
	}
}

func TestImportUnsupportedFormat(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.txt", "hello")
	_, _, err := ImportStrategiesFromFile(database, path)
	if err == nil {
		t.Error("unsupported format should return error")
	}
}

func TestImportEmptyExprSkipped(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.yaml", `
strategies:
  - name: 空表达式
    expr: ""
  - name: 正常
    expr: rsi < 30
`)
	created, updated, err := ImportStrategiesFromFile(database, path)
	if err != nil {
		t.Fatalf("ImportStrategiesFromFile failed: %v", err)
	}
	if created != 1 || updated != 0 {
		t.Errorf("created=%d updated=%d, want 1/0 (empty expr skipped)", created, updated)
	}
	dao := db.NewStrategyDAO(database.DB)
	if s, _ := dao.Get("空表达式"); s != nil {
		t.Error("empty expr strategy should not be saved")
	}
}

func TestImportOverwriteSameName(t *testing.T) {
	database := strategyFileTestDB(t)
	path := writeTempFile(t, "strategies.yaml", `
strategies:
  - name: dup
    expr: rsi < 30
`)
	created, updated, err := ImportStrategiesFromFile(database, path)
	if err != nil {
		t.Fatalf("first import failed: %v", err)
	}
	if created != 1 || updated != 0 {
		t.Errorf("first import: created=%d updated=%d, want 1/0", created, updated)
	}

	path2 := writeTempFile(t, "strategies2.yaml", `
strategies:
  - name: dup
    expr: rsi > 70
`)
	created, updated, err = ImportStrategiesFromFile(database, path2)
	if err != nil {
		t.Fatalf("second import failed: %v", err)
	}
	if created != 0 || updated != 1 {
		t.Errorf("second import: created=%d updated=%d, want 0/1", created, updated)
	}

	dao := db.NewStrategyDAO(database.DB)
	s, _ := dao.Get("dup")
	if s.FilterExpr != "rsi > 70" {
		t.Errorf("FilterExpr = %q, want rsi > 70 (overwritten)", s.FilterExpr)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	database := strategyFileTestDB(t)
	dao := db.NewStrategyDAO(database.DB)
	for _, e := range []struct{ name, expr, desc string }{
		{"A", "rsi < 30", "descA"},
		{"B", "cross_up(ma5, prev.ma5, ma10, prev.ma10)", "descB"},
	} {
		if err := dao.Save(&db.Strategy{Name: e.name, FilterExpr: e.expr, Description: e.desc}); err != nil {
			t.Fatalf("Save %s failed: %v", e.name, err)
		}
	}

	for _, format := range []string{"yaml", "yml", "toml", "json"} {
		path := filepath.Join(t.TempDir(), "out."+format)
		count, err := ExportStrategiesToFile(database, path)
		if err != nil {
			t.Fatalf("Export (%s) failed: %v", format, err)
		}
		if count != 2 {
			t.Errorf("export count (%s) = %d, want 2", format, count)
		}

		// Round-trip: import into a fresh DB and verify
		fresh := strategyFileTestDB(t)
		created, updated, err := ImportStrategiesFromFile(fresh, path)
		if err != nil {
			t.Fatalf("re-import (%s) failed: %v", format, err)
		}
		if created != 2 || updated != 0 {
			t.Errorf("re-import (%s): created=%d updated=%d, want 2/0", format, created, updated)
		}
		freshDAO := db.NewStrategyDAO(fresh.DB)
		s, err := freshDAO.Get("A")
		if err != nil || s == nil {
			t.Fatalf("Get A after round-trip (%s): %v", format, err)
		}
		if s.FilterExpr != "rsi < 30" || s.Description != "descA" {
			t.Errorf("round-trip (%s) mismatch: %+v", format, s)
		}
	}
}

func TestExportUnsupportedFormat(t *testing.T) {
	database := strategyFileTestDB(t)
	path := filepath.Join(t.TempDir(), "out.txt")
	_, err := ExportStrategiesToFile(database, path)
	if err == nil {
		t.Error("unsupported export format should return error")
	}
}
