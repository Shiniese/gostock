package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/service"
	"github.com/spf13/cobra"
)

var (
	exportPeriod   string
	exportCodes    []string
	exportAll      bool
	exportFormat   string
	exportOutput   string
	exportWithInds bool
	exportFrom     string
	exportTo       string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "导出数据",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(exportCodes) > 0 && exportAll {
			return fmt.Errorf("--codes 与 --all 不能同时指定")
		}

		period, err := db.PeriodFromString(exportPeriod)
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

		logDebug("构建导出数据: 周期=%s, 代码数=%d, 全部=%v, 含指标=%v", exportPeriod, len(exportCodes), exportAll, exportWithInds)
		rows, err := service.BuildExportRows(database, exportCodes, period, exportFrom, exportTo, exportWithInds)
		if err != nil {
			logFail("构建导出数据失败: %v", err)
			return err
		}

		write := func(w io.Writer) error {
			switch exportFormat {
			case "csv":
				return service.WriteCSV(w, rows, exportWithInds)
			case "json":
				return service.WriteJSON(w, rows, exportWithInds)
			case "table":
				return service.WriteTable(w, rows, exportWithInds)
			case "toon":
				return service.WriteTOON(w, rows, exportWithInds)
			default:
				return fmt.Errorf("不支持的格式: %s (可选 csv/json/table/toon)", exportFormat)
			}
		}

		logf("导出 %d 行数据", len(rows))
		if exportOutput != "" {
			logf("正在写入文件: %s (格式: %s)", exportOutput, exportFormat)
			f, err := os.Create(exportOutput)
			if err != nil {
				logFail("创建文件失败: %v", err)
				return err
			}
			defer f.Close()

			return write(f)
		}

		return write(os.Stdout)
	},
}

func init() {
	exportCmd.Flags().StringVarP(&exportPeriod, "period", "p", "daily", "时间周期 (daily/weekly/monthly)")
	exportCmd.Flags().StringSliceVar(&exportCodes, "codes", nil, "股票代码列表")
	exportCmd.Flags().BoolVar(&exportAll, "all", false, "导出所有股票数据（默认行为，与 --codes 互斥）")
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "toon", "输出格式 (csv/json/table/toon)")
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "输出文件路径（默认 stdout）")
	exportCmd.Flags().BoolVar(&exportWithInds, "with-indicators", false, "导出时包含指标字段")
	exportCmd.Flags().StringVar(&exportFrom, "from", "", "起始日期 (YYYY-MM-DD)")
	exportCmd.Flags().StringVar(&exportTo, "to", "", "结束日期 (YYYY-MM-DD)")
}
