package command

import (
	"fmt"
	//"time"

	"dns/config"
	"dns/constants"

	"github.com/spf13/cobra"
)

// 全局共享配置
var Cfg *config.Config
var ProviderName string

var RootCmd = &cobra.Command{
	Use:   "dnscli",
	Short: "DNS CLI tool",
	Long:  "A CLI tool to manage DNS records: create, update, delete, query, query-all",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		//t := time.Now()
		var err error
		Cfg, err = config.Load(constants.DefaultConfigPath)
		//fmt.Println("Configuration load time:", time.Since(t))
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}
		return nil
	},
}

// Execute is the main entry point
func Execute() error {

    RootCmd.SilenceUsage = true    // 出错时不打印 usage
    RootCmd.SilenceErrors = true   // 出错时不自动打印 error
	// 注册子命令
	RootCmd.AddCommand(NewCreateCmd())
	RootCmd.AddCommand(NewUpdateCmd())
	RootCmd.AddCommand(NewDeleteCmd())
	RootCmd.AddCommand(NewQueryCmd())
	RootCmd.AddCommand(NewQueryAllCmd())

	// 全局 flag
	RootCmd.PersistentFlags().StringVarP(&ProviderName, "provider", "p", "", "Specify DNS provider")

	return RootCmd.Execute()
}
