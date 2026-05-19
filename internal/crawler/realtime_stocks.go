package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const maxConcurrency = 32

// 从行情接口分页获取A股/基金/债券等全市场标的的行情数据
//
// 接口来源为行情推送服务，返回的DataJson结构包含标的的最新价、涨跌幅、成交量、成交额、
// 换手率、市盈率、市净率、涨跌额、振幅、开盘价、收盘价、最高价、最低价等近50个核心交易字段
//
// 参数:
//
//	ctx: 上下文对象，用于控制请求的超时、取消，可传递链路追踪等元信息
//	pageSize: 单页返回的标的数量，建议取值范围[1, 1000]，超过接口最大限制会返回异常
//	pageCurrent: 请求的页码，从1开始计数，传入≤0的数值会导致接口返回无效数据
//
// 返回值:
//
//	*DataJson: 接口返回的结构化行情数据，仅当请求成功、反序列化正常时非nil
//	error: 错误类型包含以下几种场景：
//	       1. 网络请求失败（超时、连接错误等）
//	       2. 接口返回非预期响应格式
//	       3. JSON反序列化失败（接口返回结构变更时触发，会同时打印错误日志）
//
// 注意事项:
//  1. 接口内置固定时间戳参数防止缓存，连续请求无需额外处理缓存问题
//  2. 请求频率过高可能触发接口限流，建议单IP请求间隔不低于100ms
//  3. 内置的签名参数ut为公共固定值，若接口校验规则变更需同步更新该参数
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
		slog.Error("反序列化失败", "page", pageCurrent, "error", err)
		return nil, err
	}

	return dataJson, nil
}

// 并发拉取全量股票列表数据
//
// 内部会自动分页拉取所有数据，通过控制并发数避免对上游服务造成过大压力：
//   - 单次请求页大小固定为 50 条
//   - 先拉取第一页获取总数据量，再并发拉取剩余分页
//   - 并发数由全局变量 maxConcurrency 控制，超出并发数的请求会排队等待
//
// 返回值说明：
//   - []Stock: 拉取到的全量股票数据集合，无数据时返回空切片而非 nil
//   - error: 仅当第一页拉取失败时返回错误；后续分页拉取失败时会打印错误日志、跳过该页数据，不会返回错误
//
// 注意事项：
// 1. 依赖分页接口 FetchPageData 实现，要求该接口返回的 Total 字段为全量数据总条数
// 2. 单页拉取失败时不会自动重试，该页数据会丢失，业务需容忍少量数据丢失场景
// 3. 最终返回的股票列表不保证和接口分页顺序一致
func FetchStocks() ([]Stock, error) {
	const pageSize = 50
	ctx := context.Background()

	firstPage, err := FetchPageData(ctx, pageSize, 1)
	if err != nil {
		return nil, fmt.Errorf("拉取第 1 页失败: %w", err)
	}
	slog.Info("拉取第 1 页成功")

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
				slog.Error("拉取失败", "page", p, "error", err)
				return
			}
			slog.Info("拉取成功", "page", p)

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
