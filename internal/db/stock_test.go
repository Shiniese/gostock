package db

import "testing"

func TestStockDAO(t *testing.T) {
	db := setupDB(t)
	dao := NewStockDAO(db.DB)

	err := dao.Upsert(&Stock{Code: "000001", Name: "平安银行"})
	if err != nil {
		t.Fatalf("Upsert() failed: %v", err)
	}

	stock, err := dao.Get("000001")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if stock == nil {
		t.Fatal("expected non-nil stock")
	}
	if stock.Name != "平安银行" {
		t.Errorf("Name = %q, want 平安银行", stock.Name)
	}

	err = dao.Upsert(&Stock{Code: "000001", Name: "平安银行(更新)"})
	if err != nil {
		t.Fatalf("Upsert() replace failed: %v", err)
	}

	updated, _ := dao.Get("000001")
	if updated.Name != "平安银行(更新)" {
		t.Errorf("after upsert Name = %q, want 平安银行(更新)", updated.Name)
	}
}

func TestStockDAOAllCodes(t *testing.T) {
	db := setupDB(t)
	dao := NewStockDAO(db.DB)

	dao.Upsert(&Stock{Code: "000001", Name: "A"})
	dao.Upsert(&Stock{Code: "000002", Name: "B"})

	codes, err := dao.AllCodes()
	if err != nil {
		t.Fatalf("AllCodes() failed: %v", err)
	}
	if len(codes) != 2 {
		t.Fatalf("got %d codes, want 2", len(codes))
	}
}

func TestStockCount(t *testing.T) {
	db := setupDB(t)
	dao := NewStockDAO(db.DB)

	count, err := dao.Count()
	if err != nil {
		t.Fatalf("Count() failed: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}

	dao.Upsert(&Stock{Code: "000001", Name: "A"})
	dao.Upsert(&Stock{Code: "000002", Name: "B"})

	count, err = dao.Count()
	if err != nil {
		t.Fatalf("Count() failed: %v", err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
}
