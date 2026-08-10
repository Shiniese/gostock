package cmd

import (
	"fmt"
	"strings"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	sexpr "github.com/Shiniese/GoStock/internal/service/expr"
	"github.com/spf13/cobra"
)

var strategyCmd = &cobra.Command{
	Use:   "strategy",
	Short: "策略管理",
	Long:  `保存、加载、列出、删除、导入、导出和运行选股策略。`,
}

var (
	strategyName       string
	strategyDesc       string
	strategyExpr       string
	strategyLoadName   string
	strategyDeleteName string
	strategyRunName    string
	strategyRunPeriod  string
	strategyRunOutput  string
	strategyRunLimit   int
	strategyRunFields  string
	strategyExportPath string
)

func openDatabase() (*db.Database, error) {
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

var strategySaveCmd = &cobra.Command{
	Use:   "save",
	Short: "保存选股策略",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyName == "" {
			return fmt.Errorf("请指定 --name")
		}
		if strings.TrimSpace(strategyExpr) == "" {
			return fmt.Errorf("请指定 --expr 表达式")
		}

		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		engine := sexpr.NewEngine()
		if _, err := engine.Compile(strategyExpr); err != nil {
			logFail("表达式编译失败: %v", err)
			return err
		}

		dao := db.NewStrategyDAO(database.DB)
		err = dao.Save(&db.Strategy{
			Name:        strategyName,
			FilterExpr:  strategyExpr,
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

		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		dao := db.NewStrategyDAO(database.DB)
		s, err := dao.Get(strategyLoadName)
		if err != nil {
			logFail("加载策略失败: %v", err)
			return err
		}
		if s == nil {
			return fmt.Errorf("策略 %q 不存在", strategyLoadName)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "名称: %s\n", s.Name)
		fmt.Fprintf(cmd.OutOrStdout(), "描述: %s\n", s.Description)
		fmt.Fprintf(cmd.OutOrStdout(), "表达式: %s\n", s.FilterExpr)
		return nil
	},
}

var strategyListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有策略",
	RunE: func(cmd *cobra.Command, args []string) error {
		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		dao := db.NewStrategyDAO(database.DB)
		strategies, err := dao.List()
		if err != nil {
			logFail("列出策略失败: %v", err)
			return err
		}
		logf("共 %d 个策略", len(strategies))
		for _, s := range strategies {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", s.Name, s.Description)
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

		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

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

var strategyImportCmd = &cobra.Command{
	Use:   "import <文件路径>",
	Short: "从文件导入策略 (yaml/toml/json)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		created, updated, err := service.ImportStrategiesFromFile(database, args[0])
		if err != nil {
			logFail("导入策略失败: %v", err)
			return err
		}
		logOK("已导入策略: 新增 %d 个，覆盖 %d 个", created, updated)
		return nil
	},
}

var strategyExportCmd = &cobra.Command{
	Use:   "export",
	Short: "导出策略到文件 (yaml/toml/json)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strategyExportPath == "" {
			return fmt.Errorf("请指定 --output 文件路径")
		}

		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		count, err := service.ExportStrategiesToFile(database, strategyExportPath)
		if err != nil {
			logFail("导出策略失败: %v", err)
			return err
		}
		logOK("已导出 %d 个策略到 %s", count, strategyExportPath)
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

		database, err := openDatabase()
		if err != nil {
			return err
		}
		defer database.Close()

		dao := db.NewStrategyDAO(database.DB)
		s, err := dao.Get(strategyRunName)
		if err != nil {
			logFail("加载策略失败: %v", err)
			return err
		}
		if s == nil {
			return fmt.Errorf("策略 %q 不存在", strategyRunName)
		}
		logf("运行策略 %q: %s", s.Name, s.FilterExpr)

		engine := sexpr.NewEngine()
		program, err := engine.Compile(s.FilterExpr)
		if err != nil {
			logFail("表达式编译失败: %v", err)
			return err
		}

		indDAO := db.NewIndicatorsDAO(database.DB)
		codes, err := indDAO.DistinctCodes(period)
		if err != nil {
			logFail("获取代码列表失败: %v", err)
			return err
		}
		logf("共 %d 只候选股票，正在筛选（并发 %d）...", len(codes), concurrency)

		candidates, err := service.BuildCandidates(database, period, codes, concurrency)
		if err != nil {
			logFail("构建候选失败: %v", err)
			return err
		}

		result, err := service.ScreenByExpr(candidates, program, engine)
		if err != nil {
			logFail("筛选失败: %v", err)
			return err
		}
		if strategyRunLimit > 0 && len(result) > strategyRunLimit {
			result = result[:strategyRunLimit]
		}
		logf("筛选完成，共 %d 只符合条件", len(result))
		var fields []string
		if strategyRunFields != "" {
			fields = strings.Split(strategyRunFields, ",")
		}
		if err := renderCandidates(cmd.OutOrStdout(), result, strategyRunOutput, fields); err != nil {
			logFail("输出结果失败: %v", err)
			return err
		}
		return nil
	},
}

func init() {
	strategySaveCmd.Flags().StringVar(&strategyName, "name", "", "策略名称")
	strategySaveCmd.Flags().StringVar(&strategyDesc, "desc", "", "策略描述")
	strategySaveCmd.Flags().StringVar(&strategyExpr, "expr", "", "筛选表达式 (如 'rsi < 30 && ma5 > ma10')")
	strategyCmd.AddCommand(strategySaveCmd)

	strategyLoadCmd.Flags().StringVar(&strategyLoadName, "name", "", "策略名称")
	strategyCmd.AddCommand(strategyLoadCmd)

	strategyCmd.AddCommand(strategyListCmd)

	strategyDeleteCmd.Flags().StringVar(&strategyDeleteName, "name", "", "策略名称")
	strategyCmd.AddCommand(strategyDeleteCmd)

	strategyCmd.AddCommand(strategyImportCmd)

	strategyExportCmd.Flags().StringVarP(&strategyExportPath, "output", "o", "", "导出文件路径")
	strategyCmd.AddCommand(strategyExportCmd)

	strategyRunCmd.Flags().StringVar(&strategyRunName, "name", "", "策略名称")
	strategyRunCmd.Flags().StringVarP(&strategyRunPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	strategyRunCmd.Flags().StringVar(&strategyRunOutput, "output", "toon", "输出格式 (table/csv/json/toon)")
	strategyRunCmd.Flags().IntVar(&strategyRunLimit, "limit", 0, "限制返回数量 (0 表示不限制)")
	strategyRunCmd.Flags().StringVar(&strategyRunFields, "fields", "", "仅返回指定字段（逗号分隔，默认K线字段）")
	strategyCmd.AddCommand(strategyRunCmd)
}
