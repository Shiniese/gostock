package cmd

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"gostock/internal/indicators"
)

var (
	filePath      string
	calcEndDate   string
	threshold     int
	calcThreshold int
)

var calcCmd = &cobra.Command{
	Use:   "calc",
	Short: "从CSV文件读取K线数据并计算股票指标",
	Long: `从指定的CSV文件读取K线数据，结合输入的结束日期和阈值参数，计算生成股票指标结果。
示例用法:
  ./gostock calc --csv ./kline.csv --end-date 20240520 --threshold 5 --calc-threshold 10`,

	PreRunE: func(cmd *cobra.Command, args []string) error {

		if strings.TrimSpace(filePath) == "" {
			return &ParameterError{Param: "csv", Reason: "CSV文件路径不能为空"}
		}

		fileInfo, err := os.Stat(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				return &ParameterError{Param: "csv", Reason: "文件不存在: " + filePath}
			}
			return &ParameterError{Param: "csv", Reason: "无法访问文件: " + err.Error()}
		}
		if fileInfo.IsDir() {
			return &ParameterError{Param: "csv", Reason: "路径指向目录而非文件: " + filePath}
		}

		if strings.TrimSpace(calcEndDate) != "" {
			_, err = time.Parse("20060102", calcEndDate)
			if err != nil {
				return &ParameterError{Param: "end-date", Reason: "日期格式错误，请使用YYYYMMDD格式: " + err.Error()}
			}
		}

		if threshold < 0 {
			return &ParameterError{Param: "threshold", Reason: "阈值不能为负数，当前值: " + strconv.Itoa(threshold)}
		}
		if calcThreshold < 0 {
			return &ParameterError{Param: "calc-threshold", Reason: "计算阈值不能为负数，当前值: " + strconv.Itoa(calcThreshold)}
		}

		return nil
	},

	RunE: func(cmd *cobra.Command, args []string) error {

		kLines, err := inputFile(filePath)
		if err != nil {
			return &RuntimeError{Step: "解析数据", Err: err}
		}

		if len(kLines) == 0 {
			cmd.Println("警告: 文件中未读取到有效K线数据")
			return nil
		}
		cmd.Printf("成功读取K线数据: %d 条\n", len(kLines))

		kLinesWithIndicator, err := indicators.CalcIndicators(kLines, calcEndDate, threshold, calcThreshold)
		if err != nil {
			return &RuntimeError{Step: "计算股票指标", Err: err}
		}
		cmd.Printf("成功计算股票指标: %d 条\n", len(kLinesWithIndicator))

		for i, ind := range kLinesWithIndicator {

			cmd.Printf("指标%d: %+v\n", i+1, ind)
		}

		format := strings.ToLower(filepath.Ext(filePath))
		if format != "" {
			format = format[1:]
		}
		outputFile(kLinesWithIndicator, filePath+"_indicator."+format, format)

		return nil
	},
}

func init() {

	calcCmd.Flags().SortFlags = false

	calcCmd.Flags().StringVarP(&filePath, "csv", "f", "", "【必填】K线数据CSV文件路径")
	calcCmd.Flags().StringVarP(&calcEndDate, "end-date", "e", "", "计算结束日期，格式YYYY-MM-DD，默认值为空，即全部计算")
	calcCmd.Flags().IntVarP(&threshold, "threshold", "t", 0, "阈值参数，默认值 0，即全部返回")
	calcCmd.Flags().IntVarP(&calcThreshold, "calc-threshold", "c", 0, "计算阈值参数，默认值 0，即全部计算")

	_ = calcCmd.MarkFlagRequired("csv")

	rootCmd.AddCommand(calcCmd)
}

type ParameterError struct {
	Param  string
	Reason string
}

func (e *ParameterError) Error() string {
	return "参数错误 [" + e.Param + "]: " + e.Reason
}

type RuntimeError struct {
	Step string
	Err  error
}

func (e *RuntimeError) Error() string {
	return "执行失败 (" + e.Step + "): " + e.Err.Error()
}
