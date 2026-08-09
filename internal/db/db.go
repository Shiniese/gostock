package db

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	DB   *gorm.DB
	path string
}

func OpenInMemory() (*Database, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open in-memory db: %w", err)
	}

	// Limit to 1 connection so all queries share the same in-memory database
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	db.Exec("PRAGMA synchronous = NORMAL")
	db.Exec("PRAGMA cache_size = -20000")
	db.Exec("PRAGMA temp_store = MEMORY")

	return &Database{DB: db}, nil
}

func Open(path string) (*Database, error) {
	dir := filepath.Dir(path)
	if dir != "" {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open db %q: %w", path, err)
	}

	// Limit concurrent writes to prevent SQLITE_BUSY
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	db.Exec("PRAGMA auto_vacuum = INCREMENTAL")
	db.Exec("PRAGMA journal_mode = WAL")
	db.Exec("PRAGMA synchronous = NORMAL")
	db.Exec("PRAGMA cache_size = -20000")
	db.Exec("PRAGMA temp_store = MEMORY")
	db.Exec("PRAGMA busy_timeout = 5000")

	return &Database{DB: db, path: path}, nil
}

func (d *Database) InitSchema() error {
	for _, table := range []string{"kline_daily", "kline_weekly", "kline_monthly"} {
		if err := d.DB.Table(table).AutoMigrate(&KlineRow{}); err != nil {
			return fmt.Errorf("auto-migrate %s: %w", table, err)
		}
	}
	for _, table := range []string{"indicators_daily", "indicators_weekly", "indicators_monthly"} {
		if err := d.DB.Table(table).AutoMigrate(&IndicatorRow{}); err != nil {
			return fmt.Errorf("auto-migrate %s: %w", table, err)
		}
	}
	if err := d.DB.Table("stocks").AutoMigrate(&Stock{}); err != nil {
		return fmt.Errorf("auto-migrate stocks: %w", err)
	}
	if err := d.DB.Table("strategies").AutoMigrate(&Strategy{}); err != nil {
		return fmt.Errorf("auto-migrate strategies: %w", err)
	}
	if err := d.DB.Table("sync_log").AutoMigrate(&SyncLogEntry{}); err != nil {
		return fmt.Errorf("auto-migrate sync_log: %w", err)
	}
	return nil
}

func (d *Database) TableExists(name string) bool {
	return d.DB.Migrator().HasTable(name)
}

func (d *Database) Close() {
	if d.DB != nil {
		sqlDB, err := d.DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

func (d *Database) Path() string {
	return d.path
}
