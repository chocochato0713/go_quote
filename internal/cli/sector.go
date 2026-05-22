package cli

import (
	"fmt"
	"os"
	"sort"

	"go_quote/internal/market"

	"github.com/spf13/cobra"
)

func newSectorCmd() *cobra.Command {
	var sectorType string

	cmd := &cobra.Command{
		Use:   "sector",
		Short: "查询板块行情",
		Long:  "查询行业板块或概念板块行情。\n示例: go_quote sector -t concept",
		Run: func(cmd *cobra.Command, args []string) {
			st := market.SectorIndustry
			if sectorType == "concept" || sectorType == "c" {
				st = market.SectorConcept
			}

			sectors, err := svc.GetSectors(st)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误: %v\n", err)
				os.Exit(1)
			}

			if len(sectors) == 0 {
				if jsonOutput {
					printJSON([]interface{}{})
				} else {
					fmt.Println("未获取到板块数据")
				}
				return
			}

			sort.Slice(sectors, func(i, j int) bool {
				return sectors[i].ChangePct > sectors[j].ChangePct
			})

			if jsonOutput {
				printJSON(sectors)
			} else {
				printSectorTable(sectors)
			}
		},
	}

	cmd.Flags().StringVarP(&sectorType, "type", "t", "industry", "板块类型: industry/concept")

	return cmd
}

func printSectorTable(sectors []market.Sector) {
	fmt.Printf("%-10s %-16s %-10s %-12s %-12s\n",
		"代码", "板块名称", "涨跌幅", "成交量", "成交额")
	fmt.Println(string(make([]byte, 65)))

	for _, s := range sectors {
		changePct := printColorPct(s.ChangePct)
		fmt.Printf("%-10s %-16s %-20s %-12s %-12s\n",
			s.Code,
			s.Name,
			changePct,
			market.FormatVolume(s.Volume),
			market.FormatAmount(s.Amount),
		)
	}
}
