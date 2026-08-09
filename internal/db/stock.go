package db

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Stock struct {
	Code      string `gorm:"primaryKey;column:code;not null"`
	Name      string `gorm:"column:name;not null;default:''"`
	Industry  string `gorm:"column:industry;not null;default:''"`
	Market    string `gorm:"column:market;not null;default:''"`
	UpdatedAt string `gorm:"column:updated_at;not null;default:''"`
}

type StockDAO struct {
	db *gorm.DB
}

func NewStockDAO(db *gorm.DB) *StockDAO {
	return &StockDAO{db: db}
}

func (d *StockDAO) Upsert(stock *Stock) error {
	return d.db.Table("stocks").Save(stock).Error
}

func (d *StockDAO) Get(code string) (*Stock, error) {
	var s Stock
	err := d.db.Table("stocks").Where("code = ?", code).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (d *StockDAO) AllCodes() ([]string, error) {
	var codes []string
	err := d.db.Table("stocks").Select("code").Order("code ASC").Pluck("code", &codes).Error
	return codes, err
}

func (d *StockDAO) Count() (int64, error) {
	var count int64
	err := d.db.Table("stocks").Count(&count).Error
	return count, err
}

func (d *StockDAO) BulkUpsert(stocks []Stock) error {
	if len(stocks) == 0 {
		return nil
	}
	batchSize := 100
	tx := d.db.Table("stocks").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		UpdateAll: true,
	})
	return tx.CreateInBatches(&stocks, batchSize).Error
}
