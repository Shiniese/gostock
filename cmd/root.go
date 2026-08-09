package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	dbPath      string
	verbose     bool
	quiet       bool
	concurrency int
	noProgress  bool
)

var rootCmd = &cobra.Command{
	Use:   "gostock",
	Short: "A股行情数据抓取、技术指标计算和条件选股工具",
	Long: `
 ██████╗  ██████╗ ███████╗████████╗ ██████╗  ██████╗██╗  ██╗
██╔════╝ ██╔═══██╗██╔════╝╚══██╔══╝██╔═══██╗██╔════╝██║ ██╔╝
██║  ███╗██║   ██║███████╗   ██║   ██║   ██║██║     █████╔╝ 
██║   ██║██║   ██║╚════██║   ██║   ██║   ██║██║     ██╔═██╗ 
╚██████╔╝╚██████╔╝███████║   ██║   ╚██████╔╝╚██████╗██║  ██╗
 ╚═════╝  ╚═════╝ ╚══════╝   ╚═╝    ╚═════╝  ╚═════╝╚═╝  ╚═╝
GoStock 是一个命令行工具，用于增量抓取 A 股行情数据、
计算技术指标、条件选股、导出数据以及管理选股策略。`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if quiet {
			setQuiet()
		} else if verbose {
			setVerbose()
			logDebug("详细模式已启用")
		}
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "./gostock.db", "SQLite 数据库路径")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "增加输出详细程度")
	rootCmd.PersistentFlags().BoolVar(&quiet, "quiet", false, "静默模式（仅输出错误，供 cron 使用）")
	rootCmd.PersistentFlags().IntVar(&concurrency, "concurrency", 10, "并发请求/计算数量")
	rootCmd.PersistentFlags().BoolVar(&noProgress, "no-progress", false, "关闭进度条")

	rootCmd.AddCommand(initDBCmd)
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(queryCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(strategyCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
