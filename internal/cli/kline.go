package cli

import (
	"fmt"
	"os"

	"go_quote/internal/market"

	"github.com/spf13/cobra"
)

func newKLineCmd() *cobra.Command {
	var klineType string
	var count int

	cmd := &cobra.Command{
		Use:   "kline <code>",
		Short: "查询K线数据",
		Long:  "查询股票K线数据，支持日K、周K、月K。\n示例: go_quote kline sh600000 -t weekly -n 30",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			code := args[0]

			kt := market.KLineDaily
			switch klineType {
			case "weekly", "w":
				kt = market.KLineWeekly
			case "monthly", "m":
				kt = market.KLineMonthly
			}

			klines, err := svc.GetKLine(code, kt, count)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误: %v\n", err)
				os.Exit(1)
			}

			if len(klines) == 0 {
				if jsonOutput {
					printJSON([]interface{}{})
				} else {
					fmt.Println("未获取到K线数据")
				}
				return
			}

			if jsonOutput {
				printJSON(klines)
			} else {
				printKLineTable(klines)
			}
		},
	}

	cmd.Flags().StringVarP(&klineType, "type", "t", "daily", "K线类型: daily/weekly/monthly")
	cmd.Flags().IntVarP(&count, "count", "n", 20, "K线数量")

	return cmd
}

func printKLineTable(klines []market.KLine) {
	fmt.Printf("%-12s %-10s %-10s %-10s %-10s %-12s\n",
		"日期", "开盘价", "收盘价", "最高价", "最低价", "成交量")
	fmt.Println(string(make([]byte, 70)))

	for _, k := range klines {
		change := k.Close - k.Open
		closePrice := printColorPrice(k.Close, change)

		fmt.Printf("%-12s %-10.2f %-10s %-10.2f %-10.2f %-12s\n",
			k.Date,
			k.Open,
			closePrice,
			k.High,
			k.Low,
			market.FormatVolume(k.Volume),
		)
	}
}
