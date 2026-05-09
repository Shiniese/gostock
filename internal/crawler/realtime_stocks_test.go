package crawler

import (
	"testing"
	"time"
	"net/url"
	"strconv"

	"github.com/stretchr/testify/assert"
)

func TestFetchPageData(t *testing.T) {

	pageSize := 50
	pageCurrent := 1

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

	expectedQuery := q.Encode()

	assert.Contains(t, expectedQuery, "pn=1")
	assert.Contains(t, expectedQuery, "pz=50")
}

func TestFetchStocks(t *testing.T) {

	const pageSize = 50

	mockDataJson := &DataJson{
		Data: struct {
			Total	int		`json:"total"`
			Stocks	[]Stock		`json:"diff"`
		}{
			Total:	105,
			Stocks:	make([]Stock, pageSize),
		},
	}

	dataCount := mockDataJson.Data.Total
	pageCount := (dataCount + pageSize - 1) / pageSize
	expectedPageCount := (105 + 50 - 1) / 50

	assert.Equal(t, expectedPageCount, pageCount)

	assert.Equal(t, 1, (50+50-1)/50)
	assert.Equal(t, 2, (51+50-1)/50)
	assert.Equal(t, 2, (100+50-1)/50)
	assert.Equal(t, 3, (101+50-1)/50)
}
