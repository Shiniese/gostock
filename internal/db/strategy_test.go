package db

import "testing"

func TestStrategySaveAndGet(t *testing.T) {
	db := setupDB(t)
	dao := NewStrategyDAO(db.DB)

	s := &Strategy{
		Name:        "low_rsi",
		FilterExpr:  "rsi < 30 && close > ma20",
		Description: "Oversold",
	}

	err := dao.Save(s)
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	got, err := dao.Get("low_rsi")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil strategy")
	}
	if got.Name != "low_rsi" {
		t.Errorf("Name = %q, want low_rsi", got.Name)
	}
	if got.FilterExpr != "rsi < 30 && close > ma20" {
		t.Errorf("FilterExpr = %q, want rsi < 30 && close > ma20", got.FilterExpr)
	}
}

func TestStrategyReplace(t *testing.T) {
	db := setupDB(t)
	dao := NewStrategyDAO(db.DB)

	dao.Save(&Strategy{Name: "x", FilterExpr: "rsi < 30"})
	dao.Save(&Strategy{Name: "x", FilterExpr: "rsi > 70"})

	got, _ := dao.Get("x")
	if got.FilterExpr != "rsi > 70" {
		t.Errorf("expected replaced expr, got %q", got.FilterExpr)
	}
}

func TestStrategyListAndDelete(t *testing.T) {
	db := setupDB(t)
	dao := NewStrategyDAO(db.DB)

	dao.Save(&Strategy{Name: "a"})
	dao.Save(&Strategy{Name: "b"})

	all, err := dao.List()
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("got %d strategies, want 2", len(all))
	}

	deleted, err := dao.Delete("a")
	if err != nil {
		t.Fatalf("Delete() failed: %v", err)
	}
	if !deleted {
		t.Error("Delete() should return true")
	}

	notFound, _ := dao.Delete("a")
	if notFound {
		t.Error("second Delete() should return false")
	}

	remained, _ := dao.List()
	if len(remained) != 1 {
		t.Fatalf("after delete got %d, want 1", len(remained))
	}
}

func TestStrategyGetMissing(t *testing.T) {
	db := setupDB(t)
	dao := NewStrategyDAO(db.DB)
	got, err := dao.Get("nope")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if got != nil {
		t.Fatal("expected nil for missing strategy")
	}
}
