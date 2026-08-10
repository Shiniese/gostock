package db

import "gorm.io/gorm"

type Strategy struct {
	Name        string `gorm:"primaryKey;column:name;not null"`
	FilterExpr  string `gorm:"column:filter_expr;not null;default:''"`
	Description string `gorm:"column:description;not null;default:''"`
	CreatedAt   string `gorm:"column:created_at;not null;default:''"`
	UpdatedAt   string `gorm:"column:updated_at;not null;default:''"`
}

type StrategyDAO struct {
	db *gorm.DB
}

func NewStrategyDAO(db *gorm.DB) *StrategyDAO {
	return &StrategyDAO{db: db}
}

func (d *StrategyDAO) Save(s *Strategy) error {
	return d.db.Table("strategies").Save(&Strategy{
		Name:        s.Name,
		FilterExpr:  s.FilterExpr,
		Description: s.Description,
	}).Error
}

func (d *StrategyDAO) Get(name string) (*Strategy, error) {
	var s Strategy
	err := d.db.Table("strategies").Where("name = ?", name).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (d *StrategyDAO) List() ([]Strategy, error) {
	var rows []Strategy
	err := d.db.Table("strategies").Order("name ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (d *StrategyDAO) Delete(name string) (bool, error) {
	r := d.db.Table("strategies").Where("name = ?", name).Delete(&Strategy{})
	if r.Error != nil {
		return false, r.Error
	}
	return r.RowsAffected > 0, nil
}
