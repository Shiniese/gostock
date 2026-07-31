package cmd

import (
	"github.com/Shiniese/GoStock/internal/db"
	"github.com/spf13/cobra"
)

var initDBCmd = &cobra.Command{
	Use:   "init-db",
	Short: "初始化数据库表结构",
	Long:  `创建所有数据表（stocks, kline_*, indicators_*, strategies, sync_log）`,
	RunE: func(cmd *cobra.Command, args []string) error {
		logf("正在打开数据库: %s", dbPath)
		database, err := db.Open(dbPath)
		if err != nil {
			logFail("打开数据库失败: %v", err)
			return err
		}
		defer database.Close()

		logf("正在初始化表结构...")
		if err := database.InitSchema(); err != nil {
			logFail("初始化数据库失败: %v", err)
			return err
		}
		logOK("数据库初始化成功")
		return nil
	},
}
