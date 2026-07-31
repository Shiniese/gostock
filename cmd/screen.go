package cmd

import (
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

var (
	screenPeriod string
	screenFilter []string
	screenSortBy string
	screenLimit  int
	screenOutput string
)

func renderCandidates(w io.Writer, candidates []service.Candidate, format string) error {
	switch format {
	case "table":
		return service.WriteScreenTable(w, candidates)
	case "csv":
		return service.WriteScreenCSV(w, candidates)
	case "json":
		return service.WriteScreenJSON(w, candidates)
	default:
		return fmt.Errorf("不支持的输出格式: %s (可选 table/csv/json)", format)
	}
}

var screenCmd = &cobra.Command{
	Use:   "screen",
	Short: "条件选股",
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(screenPeriod)
		if err != nil {
			return err
		}

		logf("正在打开数据库: %s", dbPath)
		database, err := db.Open(dbPath)
		if err != nil {
			logFail("打开数据库失败: %v", err)
			return err
		}
		defer database.Close()

		if err := database.InitSchema(); err != nil {
			logFail("初始化数据库失败: %v", err)
			return err
		}

		if len(screenFilter) == 0 {
			return fmt.Errorf("请指定至少一个 --filter 条件")
		}

		filter := service.ParseFilters(screenFilter)
		indDAO := db.NewIndicatorsDAO(database.DB)

		logf("获取有指标数据的股票列表...")
		codes, err := indDAO.DistinctCodes(period)
		if err != nil {
			logFail("获取代码列表失败: %v", err)
			return err
		}
		logf("共 %d 只股票，正在筛选（并发 %d）...", len(codes), concurrency)

		klineDAO := db.NewKlineDAO(database.DB)
		var mu sync.Mutex
		candidates := make([]service.Candidate, 0, len(codes))
		sem := make(chan struct{}, concurrency)
		var wg sync.WaitGroup
		var done atomic.Int64
		total := len(codes)

		bar := NewProgressBar(total, "筛选进度", !noProgress)
		for _, code := range codes {
			wg.Add(1)
			go func(c string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				cur, prev, err := indDAO.GetLatestWithPrev(c, period)
				if err != nil || cur == nil {
					bar.Inc()
					return
				}
				klines, err := klineDAO.GetKlines(c, period, "", "")
				if err != nil || len(klines) == 0 {
					bar.Inc()
					return
				}
				lastKline := klines[len(klines)-1]

				cand := service.Candidate{
					Code: c,
					Date: cur.Date,
					Cur: service.IndicatorSnapshot{
						MACD: cur.MACD, MACDS: cur.MACDS, MACDH: cur.MACDH,
						KDJK: cur.KDJK, KDJD: cur.KDJD, KDJJ: cur.KDJJ,
						RSI: cur.RSI, CCI: cur.CCI,
						BOLLUB: cur.BOLLUB, BOLLLB: cur.BOLLLB,
						MA20: cur.MA20, VOL5: cur.VOL5,
					},
					Kline: service.KlineSnapshot{
						Close: lastKline.Close, Volume: lastKline.Volume,
						ChangePct: lastKline.ChangePct,
					},
				}
				if prev != nil {
					cand.Prev = &service.IndicatorSnapshot{
						MACD: prev.MACD, MACDS: prev.MACDS,
						KDJK: prev.KDJK, KDJD: prev.KDJD,
						CCI: prev.CCI,
					}
				}

				mu.Lock()
				candidates = append(candidates, cand)
				mu.Unlock()
				done.Add(1)
				if verbose {
					logDebug("筛选 %s 完成 (%d/%d)", c, done.Load(), total)
				}
				bar.Inc()
			}(code)
		}
		wg.Wait()
		bar.Done()

		result := service.Screen(candidates, &filter)
		if screenSortBy != "" {
			service.SortCandidates(result, screenSortBy)
		}
		if screenLimit > 0 && len(result) > screenLimit {
			result = result[:screenLimit]
		}

		logf("筛选完成，共 %d 只候选股票，%d 只符合条件", len(candidates), len(result))
		if err := renderCandidates(cmd.OutOrStdout(), result, screenOutput); err != nil {
			logFail("输出结果失败: %v", err)
			return err
		}
		return nil
	},
}

func init() {
	screenCmd.Flags().StringVarP(&screenPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	screenCmd.Flags().StringSliceVar(&screenFilter, "filter", nil, "筛选条件 (可重复，如 --filter rsi_below=30)")
	screenCmd.Flags().StringVar(&screenSortBy, "sort-by", "", "按字段排序 (rsi/macd/cci/close/change_pct/volume/ma20)")
	screenCmd.Flags().IntVar(&screenLimit, "limit", 0, "限制返回数量 (0 表示不限制)")
	screenCmd.Flags().StringVar(&screenOutput, "output", "table", "输出格式 (table/csv/json)")
}
