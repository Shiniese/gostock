package db

import "gorm.io/gorm"

type Strategy struct {
	Name        string   `gorm:"primaryKey;column:name;not null"`
	FiltersJSON string   `gorm:"column:filters;not null;default:'[]'"`
	Description string   `gorm:"column:description;not null;default:''"`
	CreatedAt   string   `gorm:"column:created_at;not null;default:''"`
	UpdatedAt   string   `gorm:"column:updated_at;not null;default:''"`
	Filters     []string `gorm:"-"`
}

type StrategyDAO struct {
	db *gorm.DB
}

func NewStrategyDAO(db *gorm.DB) *StrategyDAO {
	return &StrategyDAO{db: db}
}

func (d *StrategyDAO) Save(s *Strategy) error {
	filtersJSON, err := marshalFilters(s.Filters)
	if err != nil {
		return err
	}
	return d.db.Table("strategies").Save(&Strategy{
		Name:        s.Name,
		FiltersJSON: filtersJSON,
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
	s.Filters = unmarshalFilters(s.FiltersJSON)
	return &s, nil
}

func (d *StrategyDAO) List() ([]Strategy, error) {
	var rows []Strategy
	err := d.db.Table("strategies").Order("name ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Filters = unmarshalFilters(rows[i].FiltersJSON)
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

func marshalFilters(filters []string) (string, error) {
	if len(filters) == 0 {
		return "[]", nil
	}
	jsonBytes := []byte{'['}
	for i, f := range filters {
		if i > 0 {
			jsonBytes = append(jsonBytes, ',')
		}
		jsonBytes = append(jsonBytes, '"')
		for _, c := range []byte(f) {
			switch c {
			case '"':
				jsonBytes = append(jsonBytes, '\\', '"')
			case '\\':
				jsonBytes = append(jsonBytes, '\\', '\\')
			default:
				jsonBytes = append(jsonBytes, c)
			}
		}
		jsonBytes = append(jsonBytes, '"')
	}
	jsonBytes = append(jsonBytes, ']')
	return string(jsonBytes), nil
}

func unmarshalFilters(jsonStr string) []string {
	if len(jsonStr) < 2 {
		return nil
	}
	jsonStr = jsonStr[1 : len(jsonStr)-1]
	if jsonStr == "" {
		return nil
	}

	var filters []string
	var current []byte
	inString := false
	escape := false

	for i := 0; i < len(jsonStr); i++ {
		c := jsonStr[i]
		if escape {
			current = append(current, c)
			escape = false
			continue
		}
		if c == '\\' {
			escape = true
			continue
		}
		if c == '"' {
			if inString {
				filters = append(filters, string(current))
				current = nil
			}
			inString = !inString
			continue
		}
		if inString {
			current = append(current, c)
		}
	}
	return filters
}
