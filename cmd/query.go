package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
	"github.com/toon-format/toon-go"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "数据查询",
	Long: `数据查询命令组，为程序化调用（agent）设计：
所有命令默认输出 TOON（Token-Oriented Object Notation）到 stdout，无日志干扰，
可用 --format json 切换为 JSON；失败时输出 error 字段到 stdout。`,
}

func writeQuery(w io.Writer, format string, v interface{}) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	default:
		b, err := toon.Marshal(v, toon.WithLengthMarkers(true))
		if err != nil {
			return err
		}
		b = append(b, '\n')
		_, err = w.Write(b)
		return err
	}
}

func writeQueryError(w io.Writer, format string, err error) {
	_ = writeQuery(w, format, map[string]string{"error": err.Error()})
}

var (
	queryPeriod string
	queryFormat string
)

var queryStockCmd = &cobra.Command{
	Use:           "stock <code>",
	SilenceErrors: true,
	SilenceUsage:  true,
	Short:         "单股快照（基本信息 + 最新K线 + 全部指标）",
	Args:          cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(queryPeriod)
		if err != nil {
			return err
		}

		database, err := db.Open(dbPath)
		if err != nil {
			return err
		}
		defer database.Close()
		if err := database.InitSchema(); err != nil {
			return err
		}

		snap, err := service.GetStockSnapshot(database, args[0], period)
		if err != nil {
			writeQueryError(cmd.OutOrStdout(), queryFormat, err)
			return err
		}
		return writeQuery(cmd.OutOrStdout(), queryFormat, snap)
	},
}

var (
	klineFrom   string
	klineTo     string
	klineLimit  int
	klineWith   bool
	klineFields string
)

var queryKlineCmd = &cobra.Command{
	Use:           "kline <code>",
	SilenceErrors: true,
	SilenceUsage:  true,
	Short:         "历史 K 线序列（可选附带指标）",
	Args:          cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(queryPeriod)
		if err != nil {
			return err
		}
		var fields []string
		if klineFields != "" {
			fields = strings.Split(klineFields, ",")
		}

		database, err := db.Open(dbPath)
		if err != nil {
			return err
		}
		defer database.Close()
		if err := database.InitSchema(); err != nil {
			return err
		}

		hist, err := service.GetKlineHistory(database, args[0], period, klineFrom, klineTo, klineLimit, klineWith, fields)
		if err != nil {
			writeQueryError(cmd.OutOrStdout(), queryFormat, err)
			return err
		}
		return writeQuery(cmd.OutOrStdout(), queryFormat, hist)
	},
}

var (
	screenFilters  []string
	screenSortBy   string
	screenLimit    int
	screenWithName bool
)

var queryScreenCmd = &cobra.Command{
	Use:           "screen",
	SilenceErrors: true,
	SilenceUsage:  true,
	Short:         "条件选股",
	RunE: func(cmd *cobra.Command, args []string) error {
		period, err := db.PeriodFromString(queryPeriod)
		if err != nil {
			return err
		}
		if len(screenFilters) == 0 {
			return fmt.Errorf("请指定至少一个 --filter 条件")
		}

		database, err := db.Open(dbPath)
		if err != nil {
			return err
		}
		defer database.Close()
		if err := database.InitSchema(); err != nil {
			return err
		}

		result, err := service.ScreenJSON(database, period, screenFilters, screenSortBy, screenLimit, screenWithName)
		if err != nil {
			writeQueryError(cmd.OutOrStdout(), queryFormat, err)
			return err
		}
		return writeQuery(cmd.OutOrStdout(), queryFormat, result)
	},
}

var (
	infoPeriod string
)

var queryInfoCmd = &cobra.Command{
	Use:           "info",
	SilenceErrors: true,
	SilenceUsage:  true,
	Short:         "数据库元信息（数据量、最新日期、同步状态）",
	RunE: func(cmd *cobra.Command, args []string) error {
		var period *db.Period
		if infoPeriod != "" {
			p, err := db.PeriodFromString(infoPeriod)
			if err != nil {
				return err
			}
			period = &p
		}

		database, err := db.Open(dbPath)
		if err != nil {
			return err
		}
		defer database.Close()
		if err := database.InitSchema(); err != nil {
			return err
		}

		info, err := service.GetDBInfo(database, period)
		if err != nil {
			writeQueryError(cmd.OutOrStdout(), queryFormat, err)
			return err
		}
		return writeQuery(cmd.OutOrStdout(), queryFormat, info)
	},
}

func init() {
	queryCmd.PersistentFlags().StringVar(&queryFormat, "format", "toon", "输出格式 (toon/json)")

	queryStockCmd.Flags().StringVarP(&queryPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	queryCmd.AddCommand(queryStockCmd)

	queryKlineCmd.Flags().StringVarP(&queryPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	queryKlineCmd.Flags().StringVar(&klineFrom, "from", "", "起始日期 (YYYY-MM-DD)")
	queryKlineCmd.Flags().StringVar(&klineTo, "to", "", "结束日期 (YYYY-MM-DD，默认最新)")
	queryKlineCmd.Flags().IntVarP(&klineLimit, "limit", "n", 30, "返回最近 N 根 (0 表示不限)")
	queryKlineCmd.Flags().BoolVar(&klineWith, "with-indicators", false, "附带指标字段")
	queryKlineCmd.Flags().StringVar(&klineFields, "fields", "", "仅返回指定指标字段（逗号分隔）")
	queryCmd.AddCommand(queryKlineCmd)

	queryScreenCmd.Flags().StringVarP(&queryPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	queryScreenCmd.Flags().StringSliceVarP(&screenFilters, "filter", "f", nil, "筛选条件 (可重复，如 --filter rsi_below=30)")
	queryScreenCmd.Flags().StringVar(&screenSortBy, "sort-by", "", "按字段排序 (rsi/macd/cci/close/change_pct/volume/ma20/buy_score)")
	queryScreenCmd.Flags().IntVar(&screenLimit, "limit", 0, "限制返回数量 (0 表示不限制)")
	queryScreenCmd.Flags().BoolVar(&screenWithName, "with-name", true, "附带股票名称")
	queryCmd.AddCommand(queryScreenCmd)

	queryInfoCmd.Flags().StringVarP(&infoPeriod, "period", "p", "", "时间周期 (daily/weekly/monthly，默认全部)")
	queryCmd.AddCommand(queryInfoCmd)
}
