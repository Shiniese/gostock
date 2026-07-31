package cmd

import (
	"fmt"

	"github.com/Shiniese/GoStock/internal/crawler"
	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

func parseAdjust(s string) (crawler.AdjustType, error) {
	switch s {
	case "", "none":
		return crawler.AdjustNone, nil
	case "qfq":
		return crawler.AdjustQfq, nil
	case "hfq":
		return crawler.AdjustHfq, nil
	}
	return crawler.AdjustNone, fmt.Errorf("未知复权类型: %s (可选 none/qfq/hfq)", s)
}

func logSync(database *db.Database, command, target string, err error, count int) {
	dao := db.NewSyncLogDAO(database.DB)
	status := "success"
	message := ""
	if err != nil {
		status = "failure"
		message = err.Error()
	}
	_ = dao.Insert(&db.SyncLogEntry{
		Command: command,
		Target:  target,
		Status:  status,
		Count:   int64(count),
		Message: message,
	})
}

var (
	updatePeriod string
	updateCodes  []string
	updateAll    bool
	updateMarket bool
	updateFrom   string
	updateAdjust string
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "增量抓取 K 线数据",
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(updatePeriod)
		if err != nil {
			return err
		}

		adjust, err := parseAdjust(updateAdjust)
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

		var codes []string
		target := "codes"
		switch {
		case updateMarket:
			target = "market"
			logf("拉取全市场股票列表...")
			var count int
			var err2 error
			codes, count, err2 = service.SyncStockList(database)
			if err2 != nil {
				logSync(database, "update", target, err2, 0)
				logFail("同步股票列表失败: %v", err2)
				return err2
			}
			logOK("已同步 %d 只 A 股", count)
		case updateAll:
			target = "all"
			klineDAO := db.NewKlineDAO(database.DB)
			codes, err = klineDAO.DistinctCodes(period)
			if err != nil {
				logFail("获取已有代码失败: %v", err)
				return err
			}
			logf("待更新 %d 只股票", len(codes))
		case len(updateCodes) > 0:
			codes = updateCodes
			logf("指定 %d 只股票", len(codes))
		default:
			return fmt.Errorf("请指定 --codes、--all 或 --market")
		}

		if len(codes) == 0 {
			logOK("没有需要更新的股票")
			logSync(database, "update", target, nil, 0)
			return nil
		}

		logDebug("启动更新: 周期=%s, 股票数=%d, 并发=%d, 复权=%s, 起始日期=%s", updatePeriod, len(codes), concurrency, updateAdjust, updateFrom)
		bar := NewProgressBar(len(codes), "更新进度", !noProgress)
		progress := func(done, total int) { bar.Inc() }
		err = service.FetchAndStoreBatchFullWithProgress(database, codes, period, updateFrom, adjust, concurrency, progress)
		bar.Done()
		if err != nil {
			logFail("更新失败: %v", err)
		} else {
			logOK("更新完成，共处理 %d 只股票", len(codes))
		}
		logSync(database, "update", target, err, len(codes))
		return err
	},
}

func init() {
	updateCmd.Flags().StringVarP(&updatePeriod, "period", "p", "daily", "K线周期 (daily/weekly/monthly)")
	updateCmd.Flags().StringSliceVar(&updateCodes, "codes", nil, "股票代码列表")
	updateCmd.Flags().BoolVar(&updateAll, "all", false, "更新所有已有数据的股票")
	updateCmd.Flags().BoolVar(&updateMarket, "market", false, "先拉取全市场股票列表再更新")
	updateCmd.Flags().StringVar(&updateFrom, "from", "", "强制从指定日期开始更新 (YYYYMMDD 或 YYYY-MM-DD，忽略已有最新数据，用于历史回补)")
	updateCmd.Flags().StringVar(&updateAdjust, "adjust", "qfq", "复权类型 (none/qfq/hfq)")
}
