package command

import (
	"fmt"
	"time"

	"dns/constants"
	"dns/provider"
	"dns/utils"

	"github.com/spf13/cobra"
)

// ----- 工具函数 -----
func getProviderOrError(domain string) (provider.Provider, error) {
	//t := time.Now()
	var prov provider.Provider
	var err error
	if ProviderName != "" {
		prov, err = provider.GetProviderByName(Cfg, ProviderName)
	} else {
		prov, err = provider.SelectProvider(Cfg, domain)
	}
	//fmt.Println("Provider selection time:", time.Since(t))
	if err != nil {
		return nil, fmt.Errorf("配置文件或命令异常: %w", err)
	}
	return prov, nil
}

// ----- 子命令 -----
func NewCreateCmd() *cobra.Command {
	var ttl int
	cmd := &cobra.Command{
		Use:     "create [domain] [target]",
		Short:   "Create a DNS record (alias: c)",
		Aliases: []string{"c"},
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			actionStart := time.Now()
			domain := args[0]
			target := args[1]
			recordType := utils.GuessRecordType(target)

			prov, err := getProviderOrError(domain)
			if err != nil {
				return err
			}

			if err := prov.Create(domain, target, recordType, ttl); err != nil {
				return fmt.Errorf("%s: %w", constants.ErrCreate, err)
			}

			fmt.Printf(constants.FormatCreateOK, domain, target, recordType, ttl)
			fmt.Println("Action execution time:", time.Since(actionStart))
			return nil
		},
	}
	cmd.Flags().IntVarP(&ttl, "ttl", "t", 600, "TTL for DNS record")
	return cmd
}

func NewUpdateCmd() *cobra.Command {
	var ttl int
	cmd := &cobra.Command{
		Use:     "update [domain] [target]",
		Short:   "Update a DNS record (alias: u)",
		Aliases: []string{"u"},
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			actionStart := time.Now()
			domain := args[0]
			target := args[1]
			recordType := utils.GuessRecordType(target)

			prov, err := getProviderOrError(domain)
			if err != nil {
				return err
			}

			if err := prov.Update(domain, target, recordType, ttl); err != nil {
				return fmt.Errorf("%s: %w", constants.ErrUpdate, err)
			}

			fmt.Printf(constants.FormatUpdateOK, domain, target, recordType, ttl)
			fmt.Println("Action execution time:", time.Since(actionStart))
			return nil
		},
	}
	cmd.Flags().IntVarP(&ttl, "ttl", "t", 600, "TTL for DNS record")
	return cmd
}

func NewDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete [domain]",
		Short:   "Delete a DNS record (alias: d)",
		Aliases: []string{"d"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			actionStart := time.Now()
			domain := args[0]

			prov, err := getProviderOrError(domain)
			if err != nil {
				return err
			}

			if err := prov.Delete(domain); err != nil {
				return fmt.Errorf("%s: %w", constants.ErrDelete, err)
			}

			fmt.Printf(constants.FormatDeleteOK, domain)
			fmt.Println("Action execution time:", time.Since(actionStart))
			return nil
		},
	}
	return cmd
}

func NewQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "query [domain]",
		Short:   "Query a single DNS record (alias: q)",
		Aliases: []string{"q"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			actionStart := time.Now()
			domain := args[0]

			prov, err := getProviderOrError(domain)
			if err != nil {
				return err
			}

			record, err := prov.Query(domain)
			if err != nil {
				return fmt.Errorf("%s: %w", constants.ErrQuery, err)
			}
			if record == nil {
				fmt.Printf("No record found for %s\n", domain)
				return nil
			}

			fmt.Printf(constants.FormatRecord, record.Name, record.Value, record.Type, record.TTL)
			fmt.Println("Action execution time:", time.Since(actionStart))
			return nil
		},
	}
	return cmd
}

func NewQueryAllCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "query-all [domain]",
		Short:   "Query all DNS records (alias: qa)",
		Aliases: []string{"qa"},
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			actionStart := time.Now()
			domain := ""
			if len(args) == 1 {
				domain = args[0]
			}

			prov, err := getProviderOrError(domain)
			if err != nil {
				return err
			}

			recordList, err := prov.QueryAll(domain)
			if err != nil {
				return fmt.Errorf("%s: %w", constants.ErrQueryAll, err)
			}

			for _, domainRecords := range recordList {
				fmt.Printf("========== Domain: %s ==========\n", domainRecords.Domain)
				for _, record := range domainRecords.Records {
					fmt.Printf(constants.FormatRecord, record.Name, record.Value, record.Type, record.TTL)
				}
				fmt.Println()
			}
			fmt.Println("Action execution time:", time.Since(actionStart))
			return nil
		},
	}
	return cmd
}
