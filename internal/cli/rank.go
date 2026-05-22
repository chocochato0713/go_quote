package cli

import (
	"fmt"
	"os"

	"go_quote/internal/market"

	"github.com/spf13/cobra"
)

func newRankCmd() *cobra.Command {
	var rankType string
	var marketFlag string
	var count int

	cmd := &cobra.Command{
		Use:   "rank",
		Short: "查询股票排行榜",
		Long:  "查询涨幅、跌幅、成交量、换手率排行榜。\n示例: go_quote rank -t rise -m sh -n 20",
		Run: func(cmd *cobra.Command, args []string) {
			rt := market.RankRise
			switch rankType {
			case "fall", "f":
				rt = market.RankFall
			case "volume", "v":
				rt = market.RankVolume
			case "turnover", "t":
				rt = market.RankTurnover
			}

			items, err := svc.GetRank(marketFlag, rt, count)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误: %v\n", err)
				os.Exit(1)
			}

			if len(items) == 0 {
				if jsonOutput {
					printJSON([]interface{}{})
				} else {
					fmt.Println("未获取到排行数据")
				}
				return
			}

			if jsonOutput {
				printJSON(items)
			} else {
				printRankTable(items)
			}
		},
	}

	cmd.Flags().StringVarP(&rankType, "type", "t", "rise", "排行类型: rise/fall/volume/turnover")
	cmd.Flags().StringVarP(&marketFlag, "market", "m", "sh", "市场: sh/sz")
	cmd.Flags().IntVarP(&count, "count", "n", 10, "排行数量")

	return cmd
}

func printRankTable(items []market.RankItem) {
	fmt.Printf("%-4s %-10s %-10s %-10s %-12s %-12s %-10s\n",
		"排名", "代码", "名称", "当前价", "涨跌幅", "成交额", "换手率(%)")
	fmt.Println(string(make([]byte, 80)))

	for i, item := range items {
		changePct := printColorPct(item.ChangePct)
		price := printColorPrice(item.Price, item.ChangePct)

		fmt.Printf("%-4d %-10s %-10s %-10s %-20s %-12s %-10.2f\n",
			i+1,
			item.Code,
			item.Name,
			price,
			changePct,
			market.FormatAmount(item.Amount),
			item.Turnover,
		)
	}
}
