package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// StrategyFileEntry is one strategy in an import/export file.
type StrategyFileEntry struct {
	Name        string `yaml:"name" json:"name" toml:"name"`
	Description string `yaml:"description,omitempty" json:"description,omitempty" toml:"description,omitempty"`
	Expr        string `yaml:"expr" json:"expr" toml:"expr"`
}

// StrategyFile is the top-level document shape for all three formats.
type StrategyFile struct {
	Strategies []StrategyFileEntry `yaml:"strategies" json:"strategies" toml:"strategies"`
}

// ImportStrategiesFromFile reads a yaml/toml/json file and upserts all
// strategies into the DB. Returns (created, updated) counts.
func ImportStrategiesFromFile(database *db.Database, path string) (created, updated int, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, fmt.Errorf("读取文件 %s: %w", path, err)
	}

	var file StrategyFile
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &file); err != nil {
			return 0, 0, fmt.Errorf("解析 YAML: %w", err)
		}
	case ".toml":
		if err := toml.Unmarshal(data, &file); err != nil {
			return 0, 0, fmt.Errorf("解析 TOML: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &file); err != nil {
			return 0, 0, fmt.Errorf("解析 JSON: %w", err)
		}
	default:
		return 0, 0, fmt.Errorf("不支持的文件格式: %s (支持 .yaml/.yml/.toml/.json)", ext)
	}

	dao := db.NewStrategyDAO(database.DB)
	for _, e := range file.Strategies {
		if strings.TrimSpace(e.Expr) == "" {
			fmt.Printf("警告: 策略 %q 表达式为空，已跳过\n", e.Name)
			continue
		}
		existing, err := dao.Get(e.Name)
		if err != nil {
			return 0, 0, fmt.Errorf("查询策略 %q: %w", e.Name, err)
		}
		if existing != nil {
			updated++
		} else {
			created++
		}
		if err := dao.Save(&db.Strategy{
			Name:        e.Name,
			FilterExpr:  e.Expr,
			Description: e.Description,
		}); err != nil {
			return 0, 0, fmt.Errorf("保存策略 %q: %w", e.Name, err)
		}
	}
	return created, updated, nil
}

// ExportStrategiesToFile writes all strategies to path in the format implied
// by the file extension. Returns the number of strategies written.
func ExportStrategiesToFile(database *db.Database, path string) (int, error) {
	dao := db.NewStrategyDAO(database.DB)
	strategies, err := dao.List()
	if err != nil {
		return 0, fmt.Errorf("列出策略: %w", err)
	}

	file := StrategyFile{
		Strategies: make([]StrategyFileEntry, 0, len(strategies)),
	}
	for _, s := range strategies {
		file.Strategies = append(file.Strategies, StrategyFileEntry{
			Name:        s.Name,
			Description: s.Description,
			Expr:        s.FilterExpr,
		})
	}

	var data []byte
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		data, err = yaml.Marshal(file)
	case ".toml":
		data, err = toml.Marshal(file)
	case ".json":
		data, err = json.MarshalIndent(file, "", "  ")
	default:
		return 0, fmt.Errorf("不支持的文件格式: %s (支持 .yaml/.yml/.toml/.json)", ext)
	}
	if err != nil {
		return 0, fmt.Errorf("序列化策略: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return 0, fmt.Errorf("写入文件 %s: %w", path, err)
	}
	return len(strategies), nil
}
