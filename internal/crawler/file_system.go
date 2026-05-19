package crawler

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gocarina/gocsv"
)

const (
	CodeNameMapFile = "code_name_map.csv"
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
