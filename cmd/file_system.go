package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"gostock/internal"

	"github.com/gocarina/gocsv"
)

func outputFile(klines []internal.Kline, outputFilepath string, format string) error {
	var writer *os.File
	var err error

	if outputFilepath != "" {
		dir := filepath.Dir(outputFilepath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %w", err)
		}
		writer, err = os.Create(outputFilepath)
		if err != nil {
			return fmt.Errorf("创建输出文件失败: %w", err)
		}
		defer writer.Close()
		slog.Info("正在将结果写入文件", "path", outputFilepath)
	} else {
		writer = os.Stdout
	}

	switch format {
	case "table":
		return outputTable(klines, writer)
	case "json":
		return outputJSON(klines, writer)
	case "csv":
		return outputCSV(klines, writer)
	default:
		return fmt.Errorf("不支持的输出格式: %s", format)
	}
}

func inputFile(filePath string) (kLines []internal.Kline, err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, &RuntimeError{Step: "打开文件", Err: err}
	}

	defer func() {
		closeErr := file.Close()
		if closeErr != nil {
			slog.Warn("警告: 关闭文件失败", "error", closeErr)
		}
	}()

	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".csv":
		kLines, err = inputCSV(file)
	case ".json":
		kLines, err = inputJSON(file)

	default:
		return nil, fmt.Errorf("不支持的文件类型: %s", ext)
	}

	return kLines, nil
}

func outputTable(klines []internal.Kline, writer *os.File) error {
	header := strings.Join(internal.Kline{}.GetJsonFields(), "\t") + "\n"
	if _, err := writer.WriteString(header); err != nil {
		return err
	}

	if _, err := writer.WriteString(strings.Repeat("-", 100) + "\n"); err != nil {
		return err
	}

	for _, k := range klines {
		line := strings.Join(k.GetFieldStringValues(), "\t") + "\n"
		if _, err := writer.WriteString(line); err != nil {
			return err
		}
	}

	return nil
}

func outputJSON(klines []internal.Kline, writer *os.File) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(klines)
	if err != nil {
		return fmt.Errorf("写入JSON文件失败: %w", err)
	}

	return nil
}

func inputJSON(reader *os.File) ([]internal.Kline, error) {
	var kLines []internal.Kline

	data, _ := io.ReadAll(reader)
	err := json.Unmarshal(data, &kLines)
	if err != nil {
		return nil, fmt.Errorf("解析JSON文件失败: %w", err)
	}

	return kLines, nil
}

func outputCSV(klines []internal.Kline, writer *os.File) error {
	gocsv.TagName = "json"

	err := gocsv.MarshalFile(klines, writer)
	if err != nil {
		return fmt.Errorf("写入CSV文件失败: %w", err)
	}

	return nil
}

func inputCSV(reader *os.File) ([]internal.Kline, error) {
	var kLines []internal.Kline
	gocsv.TagName = "json"

	err := gocsv.UnmarshalFile(reader, &kLines)
	if err != nil {
		return nil, fmt.Errorf("解析CSV文件失败: %w", err)
	}

	return kLines, nil
}
