package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gostock/internal"
)

type KlinePeriod string

const (
	KlinePeriodDaily	KlinePeriod	= "daily"
	KlinePeriodWeekly	KlinePeriod	= "weekly"
	KlinePeriodMonthly	KlinePeriod	= "monthly"
)

var periodToCode = map[KlinePeriod]string{
	KlinePeriodDaily:	"101",
	KlinePeriodWeekly:	"102",
	KlinePeriodMonthly:	"103",
}

type AdjustType string

const (
	AdjustTypeNone	AdjustType	= ""
	AdjustTypeQfq	AdjustType	= "qfq"
	AdjustTypeHfq	AdjustType	= "hfq"
)

var adjustToCode = map[AdjustType]string{
	AdjustTypeNone:	"0",
	AdjustTypeQfq:	"1",
	AdjustTypeHfq:	"2",
}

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

		fmt.Printf("反序列化失败: %v", err)
		return nil, err
	}

	kLines := make([]internal.Kline, 0, len(stockZhAHist.Data.Klines))
	for _, source := range stockZhAHist.Data.Klines {
		k := internal.Kline{
			Code:	symbol,

			Date:	source.Date,
			Open:	source.Open,
			Close:	source.Close,
			High:	source.High,
			Low:	source.Low,
			Volume:	source.Volume,
			Turnover:	source.Turnover,
			ChangePct:	source.ChangePct,
			Amplitude:	source.Amplitude,
			ChangeAmt:	source.ChangeAmt,
			TurnoverRate:	source.TurnoverRate,
		}
		kLines = append(kLines, k)
	}

	return kLines, nil
}
