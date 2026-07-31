package service

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Shiniese/GoStock/internal/crawler"
	"github.com/Shiniese/GoStock/internal/db"
)

func ThreeYearsAgo() string {
	return time.Now().AddDate(-3, 0, 0).Format("20060102")
}

func DefaultStartDate() string {
	return ThreeYearsAgo()
}

func CrawlerKlineToRow(kline *crawler.Kline, code string) db.KlineRow {
	return db.KlineRow{
		Code:         code,
		Date:         kline.Date,
		Open:         kline.Open,
		Close:        kline.Close,
		High:         kline.High,
		Low:          kline.Low,
		Volume:       kline.Volume,
		Turnover:     kline.Turnover,
		ChangePct:    kline.ChangePct,
		Amplitude:    kline.Amplitude,
		ChangeAmt:    kline.ChangeAmt,
		TurnoverRate: kline.TurnoverRate,
	}
}

func KlineRowsFromCrawler(code string, klines []crawler.Kline) []db.KlineRow {
	rows := make([]db.KlineRow, len(klines))
	for i := range klines {
		rows[i] = CrawlerKlineToRow(&klines[i], code)
	}
	return rows
}

func IsTradableAShare(code string) bool {
	if len(code) < 6 {
		return false
	}
	prefix := code[:3]
	switch prefix {
	case "600", "601", "603", "605":
		return true
	case "000", "001", "002":
		return true
	case "300", "301":
		return true
	case "688":
		return true
	case "830", "831", "832", "833", "834", "835", "836", "837", "838", "839":
		return true
	case "870", "871", "872", "873", "874":
		return true
	}
	if len(code) == 6 {
		c2 := code[:2]
		switch c2 {
		case "60", "00", "30", "68", "83", "87":
			return true
		}
	}
	return false
}

func FilterTradableStocks(stocks []crawler.Stock) []crawler.Stock {
	var result []crawler.Stock
	for _, s := range stocks {
		if IsTradableAShare(s.Code) {
			result = append(result, s)
		}
	}
	return result
}

func SyncStockList(database *db.Database) ([]string, int, error) {
	client := crawler.BuildClient()
	stocks, err := crawler.FetchAllMarketQuotes(client)
	if err != nil {
		return nil, 0, fmt.Errorf("fetch market quotes: %w", err)
	}

	if len(stocks) == 0 {
		dao := db.NewStockDAO(database.DB)
		codes, err2 := dao.AllCodes()
		if err2 != nil {
			return nil, 0, fmt.Errorf("fallback: get all codes: %w", err2)
		}
		return codes, len(codes), nil
	}

	stocks = FilterTradableStocks(stocks)
	dao := db.NewStockDAO(database.DB)

	dbStocks := make([]db.Stock, len(stocks))
	for i, s := range stocks {
		dbStocks[i] = db.Stock{
			Code:      s.Code,
			Name:      s.Name,
			Industry:  s.Industry,
			Market:    crawler.MarketFromCode(s.Code),
			UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
		}
	}

	if err := dao.BulkUpsert(dbStocks); err != nil {
		return nil, 0, fmt.Errorf("bulk upsert stocks: %w", err)
	}

	codes := make([]string, len(stocks))
	for i, s := range stocks {
		codes[i] = s.Code
	}
	return codes, len(stocks), nil
}

func fetchAndStoreCodes(database *db.Database, codes []string, period db.Period, concurrency int) error {
	return fetchAndStoreCodesWithProgress(database, codes, period, concurrency, nil)
}

func fetchAndStoreCodesWithProgress(database *db.Database, codes []string, period db.Period, concurrency int, progress ProgressFunc) error {
	return fetchAndStoreCodesWithOptions(database, codes, period, "", crawler.AdjustNone, concurrency, progress)
}

func fetchAndStoreCodesWithOptions(database *db.Database, codes []string, period db.Period, from string, adjust crawler.AdjustType, concurrency int, progress ProgressFunc) error {
	if len(codes) == 0 {
		return nil
	}

	client := crawler.BuildClient()
	klineDAO := db.NewKlineDAO(database.DB)
	var mu sync.Mutex
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	errCh := make(chan error, len(codes))
	var done int64

	for _, code := range codes {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			startDate := from
			if startDate == "" {
				latestDate, err := klineDAO.GetLatestDate(c, period)
				if err != nil {
					errCh <- fmt.Errorf("get latest date for %s: %w", c, err)
					return
				}

				startDate = DefaultStartDate()
				if latestDate != nil {
					startDate = db.NextDay(*latestDate)
					if startDate > time.Now().Format("2006-01-02") {
						return
					}
					startDate = dateToYYYYMMDD(startDate)
				}
			} else {
				startDate = dateToYYYYMMDD(startDate)
			}

			klines, err := crawler.FetchAStockKlineHistory(
				client, c, toCrawlerPeriod(period), startDate, "20500101", adjust,
			)
			if err != nil {
				errCh <- fmt.Errorf("fetch klines for %s: %w", c, err)
				return
			}
			if len(klines) == 0 {
				return
			}

			rows := KlineRowsFromCrawler(c, klines)
			mu.Lock()
			err = klineDAO.BulkUpsert(period, rows)
			mu.Unlock()
			if err != nil {
				errCh <- fmt.Errorf("upsert klines for %s: %w", c, err)
			}
			cur := int(atomic.AddInt64(&done, 1))
			if progress != nil {
				progress(cur, len(codes))
			}
		}(code)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

func FetchAndStoreBatch(database *db.Database, codes []string, period db.Period, concurrency int) error {
	return FetchAndStoreBatchWithProgress(database, codes, period, concurrency, nil)
}

func FetchAndStoreBatchWithProgress(database *db.Database, codes []string, period db.Period, concurrency int, progress ProgressFunc) error {
	return FetchAndStoreBatchFullWithProgress(database, codes, period, "", crawler.AdjustNone, concurrency, progress)
}

// FetchAndStoreBatchFullWithProgress fetches and stores K-lines with explicit
// start date override and price adjustment type. If from is empty, incremental
// mode is used (start from the day after the latest stored K-line).
func FetchAndStoreBatchFullWithProgress(database *db.Database, codes []string, period db.Period, from string, adjust crawler.AdjustType, concurrency int, progress ProgressFunc) error {
	targetCodes := codes
	if len(targetCodes) == 0 {
		stockDAO := db.NewStockDAO(database.DB)
		var err error
		targetCodes, err = stockDAO.AllCodes()
		if err != nil {
			return fmt.Errorf("get all codes: %w", err)
		}
	}
	return fetchAndStoreCodesWithOptions(database, targetCodes, period, from, adjust, concurrency, progress)
}

func toCrawlerPeriod(p db.Period) crawler.KlinePeriod {
	switch p {
	case db.Daily:
		return crawler.KlinePeriodDaily
	case db.Weekly:
		return crawler.KlinePeriodWeekly
	case db.Monthly:
		return crawler.KlinePeriodMonthly
	}
	return crawler.KlinePeriodDaily
}

func dateToYYYYMMDD(date string) string {
	if len(date) != 10 {
		return date
	}
	return date[:4] + date[5:7] + date[8:10]
}
