package db

import "testing"

func TestSyncLogInsertAndRecent(t *testing.T) {
	db := setupDB(t)
	dao := NewSyncLogDAO(db.DB)

	entry := &SyncLogEntry{
		Command: "update",
		Target:  "000001",
		Status:  "success",
		Count:   100,
		Message: "OK",
	}

	err := dao.Insert(entry)
	if err != nil {
		t.Fatalf("Insert() failed: %v", err)
	}

	recent, err := dao.Recent(10)
	if err != nil {
		t.Fatalf("Recent() failed: %v", err)
	}
	if len(recent) != 1 {
		t.Fatalf("got %d entries, want 1", len(recent))
	}
	if recent[0].Command != "update" {
		t.Errorf("Command = %q, want update", recent[0].Command)
	}
	if recent[0].Target != "000001" {
		t.Errorf("Target = %q, want 000001", recent[0].Target)
	}
	if recent[0].Status != "success" {
		t.Errorf("Status = %q, want success", recent[0].Status)
	}
	if recent[0].Count != 100 {
		t.Errorf("Count = %d, want 100", recent[0].Count)
	}
}
