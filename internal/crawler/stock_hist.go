package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"gostock/internal"
)

type KlinePeriod string

const (
	KlinePeriodDaily   KlinePeriod = "daily"
	KlinePeriodWeekly  KlinePeriod = "weekly"
	KlinePeriodMonthly KlinePeriod = "monthly"
)

var periodToCode = map[KlinePeriod]string{
	KlinePeriodDaily:   "101",
	KlinePeriodWeekly:  "102",
	KlinePeriodMonthly: "103",
}

type AdjustType string

const (
	AdjustTypeNone AdjustType = ""
	AdjustTypeQfq  AdjustType = "qfq"
	AdjustTypeHfq  AdjustType = "hfq"
)

var adjustToCode = map[AdjustType]string{
	AdjustTypeNone: "0",
	AdjustTypeQfq:  "1",
	AdjustTypeHfq:  "2",
}

// 获取中国A股股票的历史K线数据，支持日/周/月K线周期以及前复权/后复权/不复权的价格调整方式
//
// 参数说明:
//
//	symbol: A股股票代码，6开头的沪市股票(如"600000")、0/3开头的深市/创业板股票(如"000001")
//	period: K线周期，可选值：
//	        KlinePeriodDaily  日K线
//	        KlinePeriodWeekly 周K线
//	        KlinePeriodMonthly 月K线
//	startDate: 数据起始日期，格式为"YYYYMMDD"，例如"20230101"代表2023年1月1日
//	endDate: 数据结束日期，格式为"YYYYMMDD"，例如"20231231"代表2023年12月31日
//	adjust: 复权类型，可选值：
//	        AdjustTypeQfq     前复权
//	        AdjustTypeHfq     后复权
//	        空字符串          不复权
//
// 返回值:
//
//	[]internal.Kline: K线数据列表，按日期升序排列，每个元素包含开盘价、收盘价、成交量等完整K线字段
//	error: 调用失败时返回错误信息，可能的错误场景：
//	       - period参数不在可选范围内
//	       - adjust参数不在可选范围内
//	       - 网络请求异常
//	       - 接口返回数据解析失败
//
// 示例:
//
//	// 获取平安银行2023年的日K前复权数据
//	klines, err := FetchStockZhAHist("000001", KlinePeriodDaily, "20230101", "20231231", AdjustTypeQfq)
func FetchStockZhAHist(symbol string, period KlinePeriod, startDate string, endDate string, adjust AdjustType) ([]internal.Kline, error) {
	if _, ok := periodToCode[period]; !ok {
		return nil, fmt.Errorf("period参数非法，可选值: %s/%s/%s", KlinePeriodDaily, KlinePeriodWeekly, KlinePeriodMonthly)
	}
	if _, ok := adjustToCode[adjust]; !ok {
		return nil, fmt.Errorf("adjust参数非法，可选值: %s/%s/空字符串", AdjustTypeQfq, AdjustTypeHfq)
	}

	var secid string
	if strings.HasPrefix(symbol, "6") {
		secid = fmt.Sprintf("1.%s", symbol)
	} else {
		secid = fmt.Sprintf("0.%s", symbol)
	}

	q := &url.Values{}
	q.Add("fields1", "f1,f2,f3,f4,f5,f6")
	q.Add("fields2", "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f116")
	q.Add("ut", "7eea3edcaed734bea9cbfc24409ed989")
	q.Add("klt", periodToCode[period])
	q.Add("fqt", adjustToCode[adjust])
	q.Add("secid", secid)
	q.Add("beg", startDate)
	q.Add("end", endDate)
	q.Add("_", strconv.FormatInt(time.Now().UnixMilli(), 10))
	query := q.Encode()

	body, err := requestData(context.Background(), "GET", "http://push2his.eastmoney.com/api/qt/stock/kline/get", query, nil)
	if err != nil {
		return nil, err
	}

	var stockZhAHist StockZhAHist
	if err := json.Unmarshal(body, &stockZhAHist); err != nil {
		slog.Error("反序列化失败", "err", err)
		return nil, err
	}
	stockName := stockZhAHist.Data.Name

	kLines := make([]internal.Kline, 0, len(stockZhAHist.Data.Klines))
	for _, source := range stockZhAHist.Data.Klines {
		k := internal.Kline{
			Code: symbol,
			Name: stockName,

			Date:         source.Date,
			Open:         source.Open,
			Close:        source.Close,
			High:         source.High,
			Low:          source.Low,
			Volume:       source.Volume,
			Turnover:     source.Turnover,
			ChangePct:    source.ChangePct,
			Amplitude:    source.Amplitude,
			ChangeAmt:    source.ChangeAmt,
			TurnoverRate: source.TurnoverRate,
		}
		kLines = append(kLines, k)
	}

	return kLines, nil
}

func FetchAllStockZhAHist(period KlinePeriod, startDate string, endDate string, adjust AdjustType) (kLinesTotal []internal.Kline, err error) {
	allStockCodes, err := getAllStockCodes()
	if err != nil {
		return nil, err
	}
	slog.Info("所有股票代码", "数量", len(allStockCodes))

	existKlineCodes := getExistKlineCodes()
	slog.Info("已拉取的股票代码", "数量", len(existKlineCodes))

	notExistKlineCodes := removeElements(allStockCodes, existKlineCodes)
	slog.Info("待拉取的股票代码", "数量", len(notExistKlineCodes))

	sem := make(chan struct{}, maxConcurrency)
	resultChan := make(chan []internal.Kline, len(notExistKlineCodes))
	var wg sync.WaitGroup

	go func() {
		saveKlines(resultChan)
	}()

	for _, code := range notExistKlineCodes {
		wg.Add(1)
		sem <- struct{}{}

		go func(symbol string, period KlinePeriod, startDate string, endDate string, adjust AdjustType) {
			defer func() {
				<-sem
				wg.Done()
			}()

			kLines, err := FetchStockZhAHist(symbol, period, startDate, endDate, adjust)
			if err != nil {
				slog.Error("拉取股票历史数据失败", "股票代码", symbol, "error", err)
				return
			}
			slog.Info("拉取股票历史数据成功", "股票代码", symbol)

			resultChan <- kLines
		}(code, period, startDate, endDate, adjust)
	}

	wg.Wait()
	close(resultChan)

	return
}
