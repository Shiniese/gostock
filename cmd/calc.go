package cmd

import (
	"fmt"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

var (
	calcPeriod string
	calcCodes  []string
	calcAll    bool
	calcFull   bool
)

var calcCmd = &cobra.Command{
	Use:   "calc",
	Short: "计算技术指标",
	Long: `计算技术指标，支持两种模式：
  增补模式（默认）：读取全部K线，仅写入新增日期的指标行
  全量覆盖模式（--full）：读取全部K线，覆盖写入所有指标行`,
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(calcPeriod)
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
			logSync(database, "calc", period.KlineTable(), nil, 0)
			return nil
		}

		calcMode := service.ModeIncremental
		modeName := "增补模式"
		if calcFull {
			calcMode = service.ModeFull
			modeName = "全量覆盖"
		}
		logf("开始计算指标 | 模式: %s | 股票数: %d | 周期: %s", modeName, len(codes), calcPeriod)

		logDebug("启动计算: 模式=%s, 周期=%s, 股票数=%d, 并发=%d", modeName, calcPeriod, len(codes), concurrency)
		bar := NewProgressBar(len(codes), "计算进度", !noProgress)
		progress := func(done, total int) { bar.Inc() }
		err = service.CalculateAllWithProgress(database, period, codes, concurrency, calcMode, progress)
		bar.Done()
		if err != nil {
			logFail("计算失败: %v", err)
		} else {
			logOK("计算完成，共处理 %d 只股票", len(codes))
		}
		logSync(database, "calc", period.KlineTable(), err, len(codes))
		return err
	},
}

func init() {
	calcCmd.Flags().StringVarP(&calcPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	calcCmd.Flags().StringSliceVar(&calcCodes, "codes", nil, "股票代码列表")
	calcCmd.Flags().BoolVar(&calcAll, "all", false, "计算所有已有数据的股票（读取全部K线，仅增补新指标行）")
	calcCmd.Flags().BoolVar(&calcFull, "full", false, "全量覆盖重算（读取全部K线，覆盖写入所有指标行）")
}
