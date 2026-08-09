package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenInMemory(t *testing.T) {
	db, err := OpenInMemory()
	if err != nil {
		t.Fatalf("OpenInMemory() failed: %v", err)
	}
	if db == nil {
		t.Fatal("OpenInMemory() returned nil")
	}
	if db.DB == nil {
		t.Fatal("db.DB is nil")
	}
}

func TestInitSchemaCreatesAllTables(t *testing.T) {
	db, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}

	err = db.InitSchema()
	if err != nil {
		t.Fatalf("InitSchema() failed: %v", err)
	}

	expected := []string{
		"stocks",
		"kline_daily",
		"kline_weekly",
		"kline_monthly",
		"indicators_daily",
		"indicators_weekly",
		"indicators_monthly",
		"strategies",
		"sync_log",
	}

	for _, name := range expected {
		if !db.TableExists(name) {
			t.Errorf("table %q should exist after InitSchema", name)
		}
	}
}

func TestInitSchemaIsIdempotent(t *testing.T) {
	db, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}

	err = db.InitSchema()
	if err != nil {
		t.Fatal(err)
	}

	err = db.InitSchema()
	if err != nil {
		t.Fatalf("second InitSchema() should not error: %v", err)
	}

	if !db.TableExists("stocks") {
		t.Error("stocks table should exist after second InitSchema")
	}
}

func TestDatabasePath(t *testing.T) {
	mem, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Path() != "" {
		t.Errorf("in-memory Path() = %q, want empty", mem.Path())
	}

	dir, err := os.MkdirTemp("", "gostock-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "test.db")
	fdb, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fdb.Close()
	if fdb.Path() != path {
		t.Errorf("file Path() = %q, want %q", fdb.Path(), path)
	}
}

func TestOpenWithFile(t *testing.T) {
	dir, err := os.MkdirTemp("", "gostock-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q) failed: %v", path, err)
	}
	if db == nil {
		t.Fatal("Open() returned nil")
	}

	err = db.InitSchema()
	if err != nil {
		t.Fatal(err)
	}

	if !db.TableExists("kline_daily") {
		t.Error("kline_daily should exist")
	}

	db.Close()
}
