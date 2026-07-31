package crawler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const pageSize = 200
const maxConcurrency = 10

// FetchAllMarketQuotes fetches all A-share market quotes with pagination.
func FetchAllMarketQuotes(client *http.Client) ([]Stock, error) {
	firstPage, err := fetchMarketQuotePage(client, pageSize, 1)
	if err != nil {
		return nil, fmt.Errorf("first page failed: %w", err)
	}

	total := firstPage.Data.Total
	if total <= 0 {
		return nil, nil
	}

	stocks := make([]Stock, 0, total)
	stocks = append(stocks, firstPage.Data.Diff...)

	pageCount := (total + pageSize - 1) / pageSize
	if pageCount <= 1 {
		return stocks, nil
	}

	type pageResult struct {
		stocks []Stock
		err    error
	}

	sem := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup
	results := make(chan pageResult, pageCount-1)

	for page := 2; page <= pageCount; page++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			pageData, err := fetchMarketQuotePage(client, pageSize, p)
			if err != nil {
				results <- pageResult{err: err}
				return
			}
			results <- pageResult{stocks: pageData.Data.Diff}
		}(page)
	}

	wg.Wait()
	close(results)

	for r := range results {
		if r.err != nil {
			continue
		}
		stocks = append(stocks, r.stocks...)
	}

	return stocks, nil
}

func fetchMarketQuotePage(client *http.Client, pageSize, pageCurrent int) (*DataJson, error) {
	_ = pageSize
	ts := fmt.Sprintf("%d", nowMillis())
	query := fmt.Sprintf(
		"pn=%d&pz=%d&po=1&np=1&ut=bd1d9ddb04089700cf9c27f6f7426281&fltt=2&invt=2&fid=f12&fs=m:0%%20t:6,m:0%%20t:80,m:1%%20t:2,m:1%%20t:23,m:0%%20t:81%%20s:2048&fields=f2,f3,f4,f5,f6,f7,f8,f9,f10,f11,f12,f14,f15,f16,f17,f18,f20,f21,f22,f23,f24,f25,f26,f37,f38,f39,f40,f41,f45,f46,f48,f49,f57,f61,f100,f112,f113,f114,f115,f221&_=%s",
		pageCurrent, pageSize, ts,
	)

	body, err := RequestData(client, "http://82.push2.eastmoney.com/api/qt/clist/get", query)
	if err != nil {
		return nil, err
	}

	var data DataJson
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("unmarshal market data: %w", err)
	}
	return &data, nil
}

// FetchAStockKlineHistory fetches K-line history for a single stock.
func FetchAStockKlineHistory(client *http.Client, symbol string, period KlinePeriod, startDate, endDate string, adjust AdjustType) ([]Kline, error) {
	secid := Secid(symbol)
	ts := fmt.Sprintf("%d", nowMillis())

	query := fmt.Sprintf(
		"fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f116&ut=7eea3edcaed734bea9cbfc24409ed989&klt=%s&fqt=%s&secid=%s&beg=%s&end=%s&_=%s",
		period.Code(), adjust.Code(), secid, startDate, endDate, ts,
	)

	body, err := RequestData(client, "http://push2his.eastmoney.com/api/qt/stock/kline/get", query)
	if err != nil {
		return nil, err
	}

	var hist StockZhAHist
	if err := json.Unmarshal(body, &hist); err != nil {
		return nil, fmt.Errorf("unmarshal kline history: %w", err)
	}

	return hist.Data.Klines, nil
}

func nowMillis() int64 {
	return time.Now().UnixMilli()
}
