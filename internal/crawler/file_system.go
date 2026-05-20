package crawler

import (
	"encoding/csv"
	"fmt"
	"gostock/internal"
	"log/slog"
	"os"

	"github.com/gocarina/gocsv"
)

const (
	CodeNameMapFile = "code_name_map.csv"
	KlinesFile      = "klines.csv"
)

type CodeNameMap struct {
	Code string `csv:"code"`
	Name string `csv:"name"`
}

func getCodeNameMaps() ([]*CodeNameMap, error) {
	fileInfo, err := os.Stat(CodeNameMapFile)
	if err != nil || fileInfo.Size() == 0 {
		slog.Info("股票代码名称映射文件不存在，开始拉取股票列表")
		stocks, err := FetchStocks()
		if err != nil {
			return nil, fmt.Errorf("获取股票列表失败: %w", err)
		}

		codeNameMaps := make([]*CodeNameMap, len(stocks))
		for i, stock := range stocks {
			codeNameMaps[i] = &CodeNameMap{
				Code: stock.Code,
				Name: stock.Name,
			}
		}

		err = saveCodeNameMap(codeNameMaps)
		if err != nil {
			return nil, fmt.Errorf("保存股票列表失败: %w", err)
		}
		slog.Info("股票代码名称映射文件保存成功")
		return codeNameMaps, nil
	}

	file, err := os.Open(CodeNameMapFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	var codeNameMaps []*CodeNameMap
	err = gocsv.UnmarshalFile(file, &codeNameMaps)
	if err != nil {
		return nil, fmt.Errorf("解析文件失败: %w", err)
	}
	slog.Info("股票代码名称映射文件读取成功")

	return codeNameMaps, nil
}

func getAllStockCodes() ([]string, error) {
	codeNameMaps, err := getCodeNameMaps()
	if err != nil {
		return nil, err
	}

	codes := make([]string, len(codeNameMaps))
	for i, codeNameMap := range codeNameMaps {
		codes[i] = codeNameMap.Code
	}
	return codes, nil
}

func saveCodeNameMap(CodeNameMaps []*CodeNameMap) error {
	if len(CodeNameMaps) == 0 {
		return nil
	}

	clientsFile, err := os.Create(CodeNameMapFile)
	if err != nil {
		return err
	}
	defer clientsFile.Close()

	return gocsv.MarshalFile(&CodeNameMaps, clientsFile)
}

func saveKlines(klinesChan <-chan []internal.Kline) error {
	gocsv.TagName = "json"

	stat, err := os.Stat(KlinesFile)
	needWriteHeader := os.IsNotExist(err)
	if err == nil {
		needWriteHeader = stat.Size() == 0
	}

	file, err := os.OpenFile(KlinesFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if needWriteHeader {
		gocsv.MarshalCSV([]internal.Kline{}, writer)
	}

	for kLines := range klinesChan {
		if len(kLines) == 0 {
			continue
		}
		if err := gocsv.MarshalCSVWithoutHeaders(kLines, writer); err != nil {
			return err
		}
		slog.Info("保存K线数据成功", "code", kLines[0].Code)
	}
	return nil
}

func getExistKlineCodes() []string {
	gocsv.TagName = "json"

	file, err := os.Open(KlinesFile)
	if err != nil {
		return nil
	}
	defer file.Close()

	rows, err := gocsv.CSVToMaps(file)
	if err != nil {
		return nil
	}

	targetColumn := "股票代码"
	uniqueValues := make(map[string]struct{})
	for _, row := range rows {
		val, ok := row[targetColumn]
		if ok && val != "" {
			uniqueValues[val] = struct{}{}
		}
	}

	result := make([]string, 0, len(uniqueValues))
	for v := range uniqueValues {
		result = append(result, v)
	}
	return result
}

func removeElements(source []string, removeList []string) []string {
	removeSet := make(map[string]struct{}, len(removeList))
	for _, item := range removeList {
		removeSet[item] = struct{}{}
	}

	result := make([]string, 0, len(source))
	for _, item := range source {
		if _, exists := removeSet[item]; !exists {
			result = append(result, item)
		}
	}

	return result
}
