package cli

import (
	"fmt"
	"os"

	"go_quote/internal/market"

	"github.com/spf13/cobra"
)

func newQuoteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "quote <codes...>",
		Short: "查询股票实时行情",
		Long:  "查询股票实时行情，支持多只股票同时查询。\n支持市场: A股(sh/sz前缀)、港股(hk前缀)、美股(us前缀)\n示例: go_quote quote sh600000 sz000001 hk00700 usAAPL",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			quotes, err := svc.GetQuotes(args)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误: %v\n", err)
				os.Exit(1)
			}

			if len(quotes) == 0 {
				if jsonOutput {
					printJSON([]interface{}{})
				} else {
					fmt.Println("未获取到行情数据")
				}
				return
			}

			if jsonOutput {
				printJSON(quotes)
			} else {
				printQuoteTable(quotes)
			}
		},
	}
}

func printQuoteTable(quotes []market.Quote) {
	// 表头
	fmt.Printf("%-10s %-8s %-10s %-10s %-10s %-10s %-12s %-12s %-10s\n",
		"代码", "名称", "当前价", "涨跌额", "涨跌幅", "昨收", "成交量", "成交额", "时间")
	fmt.Println(string(make([]byte, 100))) // 分隔线

	for _, q := range quotes {
		changePct := printColorPct(q.ChangePct)
		price := printColorPrice(q.CurrentPrice, q.Change)
		change := fmt.Sprintf("%.2f", q.Change)
		if q.Change > 0 {
			change = fmt.Sprintf("\033[31m+%.2f\033[0m", q.Change)
		} else if q.Change < 0 {
			change = fmt.Sprintf("\033[32m%.2f\033[0m", q.Change)
		}

		fmt.Printf("%-10s %-8s %-10s %-10s %-20s %-10.2f %-12s %-12s %-10s\n",
			q.Code,
			q.Name,
			price,
			change,
			changePct,
			q.PrevClose,
			market.FormatVolume(q.Volume),
			market.FormatAmount(q.Amount),
			q.Time,
		)
	}
}
