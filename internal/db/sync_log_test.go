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

func TestSyncLogHasSuccessToday(t *testing.T) {
	db := setupDB(t)
	dao := NewSyncLogDAO(db.DB)

	ok, err := dao.HasSuccessToday("sync daily")
	if err != nil {
		t.Fatalf("HasSuccessToday() failed: %v", err)
	}
	if ok {
		t.Error("expected false with no records")
	}

	err = dao.Insert(&SyncLogEntry{Command: "sync daily", Target: "daily", Status: "failure", Count: 10})
	if err != nil {
		t.Fatalf("Insert() failed: %v", err)
	}
	ok, err = dao.HasSuccessToday("sync daily")
	if err != nil {
		t.Fatalf("HasSuccessToday() failed: %v", err)
	}
	if ok {
		t.Error("failure record should not count as success")
	}

	err = dao.Insert(&SyncLogEntry{Command: "sync daily", Target: "daily", Status: "success", Count: 10})
	if err != nil {
		t.Fatalf("Insert() failed: %v", err)
	}
	ok, err = dao.HasSuccessToday("sync daily")
	if err != nil {
		t.Fatalf("HasSuccessToday() failed: %v", err)
	}
	if !ok {
		t.Error("success record today should return true")
	}

	ok, err = dao.HasSuccessToday("sync calc")
	if err != nil {
		t.Fatalf("HasSuccessToday() failed: %v", err)
	}
	if ok {
		t.Error("different command should not match")
	}
}

func TestSyncLogLatestFinishedAt(t *testing.T) {
	db := setupDB(t)
	dao := NewSyncLogDAO(db.DB)

	ts, err := dao.LatestFinishedAt("sync daily")
	if err != nil {
		t.Fatalf("LatestFinishedAt() failed: %v", err)
	}
	if ts != nil {
		t.Errorf("expected nil for empty table, got %v", ts)
	}

	err = dao.Insert(&SyncLogEntry{Command: "sync daily", Target: "daily", Status: "success", Count: 10})
	if err != nil {
		t.Fatalf("Insert() failed: %v", err)
	}
	err = dao.Insert(&SyncLogEntry{Command: "sync daily", Target: "daily", Status: "failure", Count: 5})
	if err != nil {
		t.Fatalf("Insert() failed: %v", err)
	}

	ts, err = dao.LatestFinishedAt("sync daily")
	if err != nil {
		t.Fatalf("LatestFinishedAt() failed: %v", err)
	}
	if ts == nil || *ts == "" {
		t.Errorf("expected non-empty timestamp, got %v", ts)
	}
}
