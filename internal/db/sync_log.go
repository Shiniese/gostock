package db

import (
	"time"

	"gorm.io/gorm"
)

type SyncLogEntry struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;column:id"`
	Command    string `gorm:"column:command;not null"`
	Target     string `gorm:"column:target;not null"`
	Status     string `gorm:"column:status;not null"`
	Count      int64  `gorm:"column:count;not null;default:0"`
	StartedAt  string `gorm:"column:started_at;not null;default:''"`
	FinishedAt string `gorm:"column:finished_at;not null;default:''"`
	Message    string `gorm:"column:message;not null;default:''"`
}

type SyncLogDAO struct {
	db *gorm.DB
}

func NewSyncLogDAO(db *gorm.DB) *SyncLogDAO {
	return &SyncLogDAO{db: db}
}

func nowLocal() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func (d *SyncLogDAO) Insert(entry *SyncLogEntry) error {
	entry.StartedAt = nowLocal()
	entry.FinishedAt = nowLocal()
	return d.db.Table("sync_log").Create(entry).Error
}

func (d *SyncLogDAO) Recent(limit int64) ([]SyncLogEntry, error) {
	var entries []SyncLogEntry
	err := d.db.Table("sync_log").
		Select("command, target, status, count, message").
		Order("id DESC").
		Limit(int(limit)).
		Find(&entries).Error
	return entries, err
}

func (d *SyncLogDAO) HasSuccessToday(command string) (bool, error) {
	var count int64
	err := d.db.Table("sync_log").
		Where("command = ? AND status = 'success'", command).
		Where("date(started_at) = date('now','localtime')").
		Count(&count).Error
	return count > 0, err
}

func (d *SyncLogDAO) LatestFinishedAt(command string) (*string, error) {
	var ts *string
	err := d.db.Table("sync_log").
		Select("MAX(finished_at)").
		Where("command = ?", command).
		Row().
		Scan(&ts)
	if err != nil {
		return nil, err
	}
	return ts, nil
}
