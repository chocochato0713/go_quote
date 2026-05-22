package main

import (
	"fmt"
	"os"

	"go_quote/internal/cli"
	"go_quote/internal/market"
)

func main() {
	svc := market.NewMarketService()
	rootCmd := cli.NewRootCmd(svc)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
