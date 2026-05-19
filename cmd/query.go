package cmd

import (
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"gostock/internal/crawler"

	"github.com/spf13/cobra"
)

var (
	symbol         string
	period         string
	startDate      string
	endDate        string
	adjust         string
	format         string
	outputFilepath string
)

var QueryCmd = &cobra.Command{
	Use:   "query [股票代码]",
	Short: "沪深A股历史K线数据查询工具",
	Long: `通过股票代码查询沪深A股的历史K线数据，支持日/周/月周期、前复权/后复权/不复权，
结果可输出为表格、JSON或CSV格式，支持导出到文件。

示例:
  # 查询平安银行(000001)2023年日K前复权数据，控制台表格输出
  gostock query --symbol 000001 --period daily --start 20230101 --end 20231231 --adjust qfq

  # 查询贵州茅台(600519)全部月K后复权数据，导出为JSON文件
  gostock query -s 600519 -p monthly -a hfq -o json -f ./maotai_monthly.json

  # 查询招商银行(600036)近1年周K数据，导出为CSV
  gostock query -s 600036 -p weekly -o csv -f ./zhaoshang_weekly.csv`,

	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {

		symbol = args[0]

		if err := validateParams(); err != nil {
			return fmt.Errorf("参数校验失败: %w", err)
		}

		klines, err := crawler.FetchStockZhAHist(symbol, crawler.KlinePeriod(period), startDate, endDate, crawler.AdjustType(adjust))
		if err != nil {
			return fmt.Errorf("获取K线数据失败: %w", err)
		}

		if len(klines) == 0 {
			slog.Info("查询结果为空，请检查参数是否正确")
			return nil
		}

		return outputFile(klines, outputFilepath, format)
	},
}

func init() {
	rootCmd.AddCommand(QueryCmd)

	QueryCmd.Flags().SortFlags = false

	QueryCmd.Flags().StringVar(&startDate, "start", "20260105", "开始日期，格式YYYYMMDD")
	QueryCmd.Flags().StringVar(&endDate, "end", "20260109", "结束日期，格式YYYYMMDD")
	QueryCmd.Flags().StringVarP(&period, "period", "p", "daily", "K线周期，可选值: daily(日K), weekly(周K), monthly(月K)")
	QueryCmd.Flags().StringVarP(&adjust, "adjust", "a", "qfq", "复权类型，可选值: qfq(前复权), hfq(后复权), 空为不复权")
	QueryCmd.Flags().StringVarP(&format, "format", "F", "table", "输出格式，可选值: table, json, csv")
	QueryCmd.Flags().StringVarP(&outputFilepath, "filepath", "f", "", "输出文件路径，不指定则输出到控制台")
}

func validateParams() error {
	if ok, _ := regexp.MatchString(`^\d{6}$`, symbol); !ok {
		return fmt.Errorf("股票代码必须是6位数字，当前值: %s", symbol)
	}

	validPeriods := map[string]bool{"daily": true, "weekly": true, "monthly": true}
	if !validPeriods[period] {
		return fmt.Errorf("周期仅支持daily/weekly/monthly，当前值: %s", period)
	}

	validAdjusts := map[string]bool{"qfq": true, "hfq": true, "": true}
	if !validAdjusts[adjust] {
		return fmt.Errorf("复权类型仅支持qfq/hfq/空，当前值: %s", adjust)
	}

	dateRegex := regexp.MustCompile(`^\d{8}$`)
	if !dateRegex.MatchString(startDate) {
		return fmt.Errorf("开始日期格式错误，必须是YYYYMMDD，当前值: %s", startDate)
	}
	if !dateRegex.MatchString(endDate) {
		return fmt.Errorf("结束日期格式错误，必须是YYYYMMDD，当前值: %s", endDate)
	}

	startTime, err := time.Parse("20060102", startDate)
	if err != nil {
		return fmt.Errorf("开始日期无效: %w", err)
	}
	endTime, err := time.Parse("20060102", endDate)
	if err != nil {
		return fmt.Errorf("结束日期无效: %w", err)
	}
	if startTime.After(endTime) {
		return fmt.Errorf("开始日期不能晚于结束日期")
	}

	validOutputs := map[string]bool{"table": true, "json": true, "csv": true}
	if !validOutputs[format] {
		return fmt.Errorf("输出格式仅支持table/json/csv，当前值: %s", format)
	}

	return nil
}
