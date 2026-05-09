package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gostock/internal"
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
		fmt.Printf("正在将结果写入文件: %s\n", outputFilepath)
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
			fmt.Println("警告: 关闭文件失败: \n", closeErr)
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

	header := "日期\t开盘价\t收盘价\t最高价\t最低价\t成交量\t成交额\t振幅(%)\t涨跌幅(%)\t涨跌额\t换手率(%)\n"
	if _, err := writer.WriteString(header); err != nil {
		return err
	}

	if _, err := writer.WriteString("---------------------------------------------------------------------------------------------------\n"); err != nil {
		return err
	}

	for _, k := range klines {
		line := fmt.Sprintf("%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f%%\t%.2f%%\t%.2f\t%.2f%%\n",
			k.Date, k.Open, k.Close, k.High, k.Low, k.Volume, k.Turnover, k.Amplitude, k.ChangePct, k.ChangeAmt, k.TurnoverRate,
		)
		if _, err := writer.WriteString(line); err != nil {
			return err
		}
	}
	fmt.Printf("\n共查询到%d条K线数据\n", len(klines))
	return nil
}

func outputJSON(klines []internal.Kline, writer *os.File) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(klines)
}

func inputJSON(reader *os.File) ([]internal.Kline, error) {

	var kLines []internal.Kline

	data, _ := io.ReadAll(reader)
	fmt.Println(string(data))

	json.Unmarshal(data, &kLines)

	return kLines, nil
}

func outputCSV(klines []internal.Kline, writer *os.File) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	header := klines[0].GetJsonFields()
	if klines[0].StockIndicator != nil {
		header = append(klines[0].GetJsonFields(), klines[0].StockIndicator.GetJsonFields()...)
	}

	if err := csvWriter.Write(header); err != nil {
		return err
	}

	for _, k := range klines {
		row := k.GetFieldStringValues()
		if k.StockIndicator != nil {
			row = append(k.GetFieldStringValues(), k.StockIndicator.GetFieldStringValues()...)
		}

		if err := csvWriter.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func inputCSV(reader *os.File) ([]internal.Kline, error) {
	csvReader := csv.NewReader(reader)

	csvReader.TrimLeadingSpace = true

	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("读取CSV表头失败: %w", err)
	}

	expectedHeader := internal.Kline{}.GetJsonFields()
	for i := range expectedHeader {
		if header[i] != expectedHeader[i] {
			return nil, fmt.Errorf("CSV格式不匹配，第%d列表头应为'%s'，实际为'%s'",
				i+1, expectedHeader[i], header[i])
		}
	}

	records, err := csvReader.ReadAll()
	fmt.Println(records[0])

	if err != nil {
		return nil, fmt.Errorf("读取CSV数据失败: %w", err)
	}

	klines := make([]internal.Kline, 0, len(records))
	for rowIdx, record := range records {

		lineNum := rowIdx + 2
		var k internal.Kline

		err := k.ParseStringArr2Kline(record)
		if err != nil {
			return nil, fmt.Errorf("第%d行数据解析失败: %v, 错误: %w", lineNum, record, err)
		}

		klines = append(klines, k)
	}

	return klines, nil
}
