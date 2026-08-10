package cmd

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

var strategyCmd = &cobra.Command{
	Use:   "strategy",
	Short: "策略管理",
	Long:  `保存、加载、列出、删除和运行选股策略。`,
}

var (
	strategyName       string
	strategyDesc       string
	strategyFilters    []string
	strategyLoadName   string
	strategyDeleteName string
	strategyRunName    string
	strategyRunPeriod  string
	strategyRunOutput  string
	strategyRunLimit   int
)

var strategySaveCmd = &cobra.Command{
	Use:   "save",
	Short: "保存选股策略",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyName == "" {
			return fmt.Errorf("请指定 --name")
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

		dao := db.NewStrategyDAO(database.DB)
		err = dao.Save(&db.Strategy{
			Name:        strategyName,
			Filters:     strategyFilters,
			Description: strategyDesc,
		})
		if err != nil {
			logFail("保存策略失败: %v", err)
			return err
		}
		logOK("策略 %q 已保存", strategyName)
		return nil
	},
}

var strategyLoadCmd = &cobra.Command{
	Use:   "load",
	Short: "加载策略详情",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyLoadName == "" {
			return fmt.Errorf("请指定 --name")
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

		dao := db.NewStrategyDAO(database.DB)
		s, err := dao.Get(strategyLoadName)
		if err != nil {
			logFail("加载策略失败: %v", err)
			return err
		}
		if s == nil {
			return fmt.Errorf("策略 %q 不存在", strategyLoadName)
		}

		fmt.Printf("名称: %s\n", s.Name)
		fmt.Printf("描述: %s\n", s.Description)
		fmt.Printf("条件: %s\n", strings.Join(s.Filters, ", "))
		return nil
	},
}

var strategyListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有策略",
	RunE: func(cmd *cobra.Command, args []string) error {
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

		dao := db.NewStrategyDAO(database.DB)
		strategies, err := dao.List()
		if err != nil {
			logFail("列出策略失败: %v", err)
			return err
		}
		logf("共 %d 个策略", len(strategies))
		for _, s := range strategies {
			fmt.Printf("%s\t%s\n", s.Name, s.Description)
		}
		return nil
	},
}

var strategyDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "删除策略",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyDeleteName == "" {
			return fmt.Errorf("请指定 --name")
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

		dao := db.NewStrategyDAO(database.DB)
		ok, err := dao.Delete(strategyDeleteName)
		if err != nil {
			logFail("删除策略失败: %v", err)
			return err
		}
		if !ok {
			return fmt.Errorf("策略 %q 不存在", strategyDeleteName)
		}
		logOK("策略 %q 已删除", strategyDeleteName)
		return nil
	},
}

var strategyRunCmd = &cobra.Command{
	Use:   "run",
	Short: "运行策略选股",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyRunName == "" {
			return fmt.Errorf("请指定 --name")
		}

		period, err := db.PeriodFromString(strategyRunPeriod)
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

		dao := db.NewStrategyDAO(database.DB)
		s, err := dao.Get(strategyRunName)
		if err != nil {
			logFail("加载策略失败: %v", err)
			return err
		}
		if s == nil {
			return fmt.Errorf("策略 %q 不存在", strategyRunName)
		}
		logf("运行策略 %q: %s", s.Name, strings.Join(s.Filters, ", "))

		filter := service.ParseFilters(s.Filters)
		indDAO := db.NewIndicatorsDAO(database.DB)
		codes, err := indDAO.DistinctCodes(period)
		if err != nil {
			logFail("获取代码列表失败: %v", err)
			return err
		}
		logf("共 %d 只候选股票，正在筛选（并发 %d）...", len(codes), concurrency)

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
				lastK := klines[len(klines)-1]

				cand := service.Candidate{
					Code: c, Date: cur.Date,
					Cur: service.IndicatorSnapshot{
						MACD: cur.MACD, MACDS: cur.MACDS, MACDH: cur.MACDH,
						KDJK: cur.KDJK, KDJD: cur.KDJD, KDJJ: cur.KDJJ,
						RSI: cur.RSI, CCI: cur.CCI,
						BOLLUB: cur.BOLLUB, BOLLLB: cur.BOLLLB,
						MA20: cur.MA20, VOL5: cur.VOL5,
					},
					Kline: service.KlineSnapshot{
						Close: lastK.Close, Volume: lastK.Volume,
						ChangePct: lastK.ChangePct,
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
		if strategyRunLimit > 0 && len(result) > strategyRunLimit {
			result = result[:strategyRunLimit]
		}
		logf("筛选完成，共 %d 只符合条件", len(result))
		if err := renderCandidates(cmd.OutOrStdout(), result, strategyRunOutput); err != nil {
			logFail("输出结果失败: %v", err)
			return err
		}
		return nil
	},
}

func init() {
	strategySaveCmd.Flags().StringVar(&strategyName, "name", "", "策略名称")
	strategySaveCmd.Flags().StringVar(&strategyDesc, "desc", "", "策略描述")
	strategySaveCmd.Flags().StringSliceVar(&strategyFilters, "filter", nil, "筛选条件")
	strategyCmd.AddCommand(strategySaveCmd)

	strategyLoadCmd.Flags().StringVar(&strategyLoadName, "name", "", "策略名称")
	strategyCmd.AddCommand(strategyLoadCmd)

	strategyCmd.AddCommand(strategyListCmd)

	strategyDeleteCmd.Flags().StringVar(&strategyDeleteName, "name", "", "策略名称")
	strategyCmd.AddCommand(strategyDeleteCmd)

	strategyRunCmd.Flags().StringVar(&strategyRunName, "name", "", "策略名称")
	strategyRunCmd.Flags().StringVarP(&strategyRunPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	strategyRunCmd.Flags().StringVar(&strategyRunOutput, "output", "toon", "输出格式 (table/csv/json/toon)")
	strategyRunCmd.Flags().IntVar(&strategyRunLimit, "limit", 0, "限制返回数量 (0 表示不限制)")
	strategyCmd.AddCommand(strategyRunCmd)
}
