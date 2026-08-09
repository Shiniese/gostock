package cmd

import (
	"fmt"

	"github.com/Shiniese/GoStock/internal/crawler"
	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "数据同步",
	Long: `数据同步命令组，用于拉取 K 线数据、计算技术指标。
适合通过 cron 定时执行，--quiet 静默模式下仅错误输出到 stderr。`,
}

var (
	syncPeriod string
	syncFrom   string
	syncAdjust string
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

func progressEnabled() bool {
	return !noProgress && !quiet
}

func openDB() (*db.Database, error) {
	logf("正在打开数据库: %s", dbPath)
	database, err := db.Open(dbPath)
	if err != nil {
		logFail("打开数据库失败: %v", err)
		return nil, err
	}
	if err := database.InitSchema(); err != nil {
		logFail("初始化数据库失败: %v", err)
		database.Close()
		return nil, err
	}
	return database, nil
}

var syncDailyCmd = &cobra.Command{
	Use:   "daily",
	Short: "一键每日同步（股票列表 + K线 + 指标）",
	Long: `一键每日同步：拉取全市场股票列表、增量抓取 K 线、增量计算技术指标。
内置幂等检查：当日已成功执行过则直接退出。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(syncPeriod)
		if err != nil {
			return err
		}
		adjust, err := parseAdjust(syncAdjust)
		if err != nil {
			return err
		}

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		syncDAO := db.NewSyncLogDAO(database.DB)
		done, err := syncDAO.HasSuccessToday("sync daily")
		if err != nil {
			logFail("幂等检查失败: %v", err)
			return err
		}
		if done {
			logOK("今日 sync daily 已成功执行，跳过")
			return nil
		}

		target := "daily"
		logf("拉取全市场股票列表...")
		codes, count, err := service.SyncStockList(database)
		if err != nil {
			logSync(database, "sync daily", target, err, 0)
			logFail("同步股票列表失败: %v", err)
			return err
		}
		logOK("已同步 %d 只 A 股", count)

		if len(codes) == 0 {
			logOK("没有需要更新的股票")
			logSync(database, "sync daily", target, nil, 0)
			return nil
		}

		logDebug("启动更新: 周期=%s, 股票数=%d, 并发=%d, 复权=%s", syncPeriod, len(codes), concurrency, syncAdjust)
		bar := NewProgressBar(len(codes), "更新进度", progressEnabled())
		progress := func(done, total int) { bar.Inc() }
		err = service.FetchAndStoreBatchFullWithProgress(database, codes, period, syncFrom, adjust, concurrency, progress)
		bar.Done()
		if err != nil {
			logFail("更新失败: %v", err)
			logSync(database, "sync daily", target, err, len(codes))
			return err
		}
		logOK("更新完成，共处理 %d 只股票", len(codes))

		logf("开始计算指标 | 全量覆盖 | 股票数: %d | 周期: %s", len(codes), syncPeriod)
		calcBar := NewProgressBar(len(codes), "计算进度", progressEnabled())
		calcProgress := func(done, total int) { calcBar.Inc() }
		err = service.CalculateAllWithProgress(database, period, codes, concurrency, calcProgress)
		calcBar.Done()
		if err != nil {
			logFail("计算失败: %v", err)
			logSync(database, "sync daily", target, err, len(codes))
			return err
		}
		logOK("计算完成，共处理 %d 只股票", len(codes))
		logSync(database, "sync daily", target, nil, len(codes))
		return nil
	},
}

var (
	updateCodes []string
	updateAll   bool
)

var syncUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "增量抓取 K 线数据",
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(syncPeriod)
		if err != nil {
			return err
		}
		adjust, err := parseAdjust(syncAdjust)
		if err != nil {
			return err
		}

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		var codes []string
		target := "codes"
		switch {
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
			return fmt.Errorf("请指定 --codes 或 --all（同步股票列表请用 sync list-stocks）")
		}

		if len(codes) == 0 {
			logOK("没有需要更新的股票")
			logSync(database, "sync update", target, nil, 0)
			return nil
		}

		logDebug("启动更新: 周期=%s, 股票数=%d, 并发=%d, 复权=%s, 起始日期=%s", syncPeriod, len(codes), concurrency, syncAdjust, syncFrom)
		bar := NewProgressBar(len(codes), "更新进度", progressEnabled())
		progress := func(done, total int) { bar.Inc() }
		err = service.FetchAndStoreBatchFullWithProgress(database, codes, period, syncFrom, adjust, concurrency, progress)
		bar.Done()
		if err != nil {
			logFail("更新失败: %v", err)
		} else {
			logOK("更新完成，共处理 %d 只股票", len(codes))
		}
		logSync(database, "sync update", target, err, len(codes))
		return err
	},
}

var (
	calcCodes []string
	calcAll   bool
)

var syncCalcCmd = &cobra.Command{
	Use:   "calc",
	Short: "计算技术指标（全量覆盖）",
	Long: `计算技术指标：读取全部K线，计算全部指标，覆盖写入所有指标行。
使用 --all 计算所有已有数据的股票，或 --codes 指定股票。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(syncPeriod)
		if err != nil {
			return err
		}

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		var codes []string
		if calcAll {
			klineDAO := db.NewKlineDAO(database.DB)
			codes, err = klineDAO.DistinctCodes(period)
			if err != nil {
				logFail("获取代码列表失败: %v", err)
				return err
			}
		} else if len(calcCodes) > 0 {
			codes = calcCodes
		} else {
			return fmt.Errorf("请指定 --codes（指定股票）或 --all（全部股票）")
		}

		if len(codes) == 0 {
			logOK("没有需要计算的股票")
			logSync(database, "sync calc", period.KlineTable(), nil, 0)
			return nil
		}

		logf("开始计算指标 | 全量覆盖 | 股票数: %d | 周期: %s", len(codes), syncPeriod)

		logDebug("启动计算: 周期=%s, 股票数=%d, 并发=%d", syncPeriod, len(codes), concurrency)
		bar := NewProgressBar(len(codes), "计算进度", progressEnabled())
		progress := func(done, total int) { bar.Inc() }
		err = service.CalculateAllWithProgress(database, period, codes, concurrency, progress)
		bar.Done()
		if err != nil {
			logFail("计算失败: %v", err)
		} else {
			logOK("计算完成，共处理 %d 只股票", len(codes))
		}
		logSync(database, "sync calc", period.KlineTable(), err, len(codes))
		return err
	},
}

var syncListStocksCmd = &cobra.Command{
	Use:   "list-stocks",
	Short: "同步全市场股票列表",
	RunE: func(cmd *cobra.Command, args []string) error {
		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		target := "market"
		logf("拉取全市场股票列表...")
		_, count, err := service.SyncStockList(database)
		if err != nil {
			logSync(database, "sync list-stocks", target, err, 0)
			logFail("同步股票列表失败: %v", err)
			return err
		}
		logOK("已同步 %d 只 A 股", count)
		logSync(database, "sync list-stocks", target, nil, count)
		return nil
	},
}

func init() {
	syncDailyCmd.Flags().StringVarP(&syncPeriod, "period", "p", "daily", "K线周期 (daily/weekly/monthly)")
	syncDailyCmd.Flags().StringVar(&syncFrom, "from", "", "强制从指定日期开始更新 (YYYYMMDD 或 YYYY-MM-DD，忽略已有最新数据，用于历史回补)")
	syncDailyCmd.Flags().StringVar(&syncAdjust, "adjust", "qfq", "复权类型 (none/qfq/hfq)")
	syncCmd.AddCommand(syncDailyCmd)

	syncUpdateCmd.Flags().StringVarP(&syncPeriod, "period", "p", "daily", "K线周期 (daily/weekly/monthly)")
	syncUpdateCmd.Flags().StringSliceVar(&updateCodes, "codes", nil, "股票代码列表")
	syncUpdateCmd.Flags().BoolVar(&updateAll, "all", false, "更新所有已有数据的股票")
	syncUpdateCmd.Flags().StringVar(&syncFrom, "from", "", "强制从指定日期开始更新 (YYYYMMDD 或 YYYY-MM-DD，忽略已有最新数据，用于历史回补)")
	syncUpdateCmd.Flags().StringVar(&syncAdjust, "adjust", "qfq", "复权类型 (none/qfq/hfq)")
	syncCmd.AddCommand(syncUpdateCmd)

	syncCalcCmd.Flags().StringVarP(&syncPeriod, "period", "p", "daily", "K线周期 (daily/weekly/monthly)")
	syncCalcCmd.Flags().StringSliceVar(&calcCodes, "codes", nil, "股票代码列表")
	syncCalcCmd.Flags().BoolVar(&calcAll, "all", false, "计算所有已有数据的股票（读取全部K线，全量覆盖写入所有指标行）")
	syncCmd.AddCommand(syncCalcCmd)

	syncCmd.AddCommand(syncListStocksCmd)
}
