package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const maxConcurrency = 32

func FetchPageData(ctx context.Context, pageSize int, pageCurrent int) (*DataJson, error) {

	q := &url.Values{}

	q.Set("pn", strconv.Itoa(pageCurrent))
	q.Set("pz", strconv.Itoa(pageSize))
	q.Set("po", "1")
	q.Set("np", "1")
	q.Set("ut", "bd1d9ddb04089700cf9c27f6f7426281")
	q.Set("fltt", "2")
	q.Set("invt", "2")
	q.Set("fid", "f12")
	q.Set("fs", "m:0 t:6,m:0 t:80,m:1 t:2,m:1 t:23,m:0 t:81 s:2048")
	q.Set("fields", "f2,f3,f4,f5,f6,f7,f8,f9,f10,f11,f12,f14,f15,f16,f17,f18,f20,f21,f22,f23,f24,f25,f26,f37,f38,f39,f40,f41,f45,f46,f48,f49,f57,f61,f100,f112,f113,f114,f115,f221")

	q.Set("_", strconv.FormatInt(time.Now().UnixMilli(), 10))

	query := q.Encode()

	body, err := requestData(ctx, "GET", "http://82.push2.eastmoney.com/api/qt/clist/get", query, nil)
	if err != nil {
		return nil, err
	}

	var dataJson *DataJson
	if err := json.Unmarshal(body, &dataJson); err != nil {

		fmt.Printf("第%d页反序列化失败: %v", pageCurrent, err)
		return nil, err
	}

	return dataJson, nil
}

func FetchStocks() ([]Stock, error) {
	const pageSize = 50
	ctx := context.Background()

	firstPage, err := FetchPageData(ctx, pageSize, 1)
	if err != nil {
		return nil, fmt.Errorf("拉取第 1 页失败: %w", err)
	}
	fmt.Println("拉取第 1 页成功")

	total := firstPage.Data.Total
	if total <= 0 {
		return []Stock{}, nil
	}

	stocks := make([]Stock, 0, total)

	stocks = append(stocks, firstPage.Data.Stocks...)

	pageCount := (total + pageSize - 1) / pageSize
	if pageCount <= 1 {
		return stocks, nil
	}

	sem := make(chan struct{}, maxConcurrency)

	resultChan := make(chan []Stock, pageCount-1)
	var wg sync.WaitGroup

	for page := 2; page <= pageCount; page++ {
		wg.Add(1)

		sem <- struct{}{}

		go func(p int) {

			defer func() {
				<-sem
				wg.Done()
			}()

			pageData, err := FetchPageData(ctx, pageSize, p)
			if err != nil {
				fmt.Printf("拉取第 %d 页失败: %s\n", p, err.Error())
				return
			}
			fmt.Printf("拉取第 %d 页成功\n", p)

			resultChan <- pageData.Data.Stocks
		}(page)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for pageStocks := range resultChan {
		stocks = append(stocks, pageStocks...)
	}

	return stocks, nil
}
