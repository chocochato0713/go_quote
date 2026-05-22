package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"go_quote/internal/market"

	"github.com/spf13/cobra"
)

var svc *market.MarketService
var jsonOutput bool

func NewRootCmd(service *market.MarketService) *cobra.Command {
	svc = service

	rootCmd := &cobra.Command{
		Use:   "go_quote",
		Short: "go_quote - 金融行情CLI工具",
		Long:  "go_quote 是一个金融行情数据获取工具，支持A股、港股、美股实时行情、K线、板块和排行数据查询。",
	}

	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "以JSON格式输出")

	rootCmd.AddCommand(newQuoteCmd())
	rootCmd.AddCommand(newKLineCmd())
	rootCmd.AddCommand(newSectorCmd())
	rootCmd.AddCommand(newRankCmd())

	return rootCmd
}

func printJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "错误: JSON序列化失败: %v\n", err)
		os.Exit(1)
	}
}

// printColorPct 打印带颜色的涨跌幅
func printColorPct(pct float64) string {
	if pct > 0 {
		return fmt.Sprintf("\033[31m+%.2f%%\033[0m", pct) // 红色涨
	} else if pct < 0 {
		return fmt.Sprintf("\033[32m%.2f%%\033[0m", pct) // 绿色跌
	}
	return fmt.Sprintf("%.2f%%", pct)
}

// printColorPrice 打印带颜色的价格
func printColorPrice(price, change float64) string {
	if change > 0 {
		return fmt.Sprintf("\033[31m%.2f\033[0m", price)
	} else if change < 0 {
		return fmt.Sprintf("\033[32m%.2f\033[0m", price)
	}
	return fmt.Sprintf("%.2f", price)
}
