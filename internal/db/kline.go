package db

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Period int

const (
	Daily Period = iota
	Weekly
	Monthly
)

func (p Period) KlineTable() string {
	switch p {
	case Daily:
		return "kline_daily"
	case Weekly:
		return "kline_weekly"
	case Monthly:
		return "kline_monthly"
	}
	return "kline_daily"
}

func (p Period) IndicatorsTable() string {
	switch p {
	case Daily:
		return "indicators_daily"
	case Weekly:
		return "indicators_weekly"
	case Monthly:
		return "indicators_monthly"
	}
	return "indicators_daily"
}

func PeriodFromString(s string) (Period, error) {
	switch s {
	case "daily":
		return Daily, nil
	case "weekly":
		return Weekly, nil
	case "monthly":
		return Monthly, nil
	}
	return Daily, fmt.Errorf("unknown period: %s", s)
}

type KlineRow struct {
	Code         string  `gorm:"primaryKey;not null"`
	Date         string  `gorm:"primaryKey;not null"`
	Open         float64 `gorm:"not null;default:0"`
	Close        float64 `gorm:"not null;default:0"`
	High         float64 `gorm:"not null;default:0"`
	Low          float64 `gorm:"not null;default:0"`
	Volume       float64 `gorm:"not null;default:0"`
	Turnover     float64 `gorm:"not null;default:0"`
	ChangePct    float64 `gorm:"not null;default:0"`
	Amplitude    float64 `gorm:"not null;default:0"`
	ChangeAmt    float64 `gorm:"not null;default:0"`
	TurnoverRate float64 `gorm:"not null;default:0"`
}

type KlineDAO struct {
	db *gorm.DB
}

func NewKlineDAO(db *gorm.DB) *KlineDAO {
	return &KlineDAO{db: db}
}

func (d *KlineDAO) BulkUpsert(period Period, rows []KlineRow) error {
	if len(rows) == 0 {
		return nil
	}
	batchSize := 50
	tx := d.db.Table(period.KlineTable()).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}, {Name: "date"}},
		UpdateAll: true,
	})
	return tx.CreateInBatches(&rows, batchSize).Error
}

func (d *KlineDAO) GetKlines(code string, period Period, from, to string) ([]KlineRow, error) {
	query := d.db.Table(period.KlineTable()).Where("code = ?", code).Order("date ASC")

	if from != "" {
		query = query.Where("date >= ?", from)
	}
	if to != "" {
		query = query.Where("date <= ?", to)
	}

	var rows []KlineRow
	err := query.Find(&rows).Error
	return rows, err
}

func (d *KlineDAO) DistinctCodes(period Period) ([]string, error) {
	var codes []string
	err := d.db.Table(period.KlineTable()).
		Select("DISTINCT code").
		Order("code ASC").
		Pluck("code", &codes).Error
	return codes, err
}

func (d *KlineDAO) GetLatestDate(code string, period Period) (*string, error) {
	var date *string
	err := d.db.Table(period.KlineTable()).
		Select("MAX(date)").
		Where("code = ?", code).
		Row().
		Scan(&date)
	if err != nil {
		return nil, err
	}
	return date, nil
}

func (d *KlineDAO) Count(period Period, code string) (int64, error) {
	var count int64
	query := d.db.Table(period.KlineTable())
	if code != "" {
		query = query.Where("code = ?", code)
	}
	err := query.Count(&count).Error
	return count, err
}

func NextDay(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}

func YYYYMMDDToISO(date string) string {
	if len(date) == 8 {
		return date[:4] + "-" + date[4:6] + "-" + date[6:8]
	}
	return date
}
