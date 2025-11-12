package main

import (
	"log"

	"github.com/Syaril90/tradebot/internal/adapters/marketdata"
	"github.com/Syaril90/tradebot/internal/app"
	"github.com/Syaril90/tradebot/internal/domain"
	"github.com/Syaril90/tradebot/internal/infra/config"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal(err)
	}
	pair := cfg.Pairs[0]

	p := domain.NewPortfolio(500, 0, 0) // RM500 cash, 0 BTC to start (demo)
	feed := marketdata.NewStub(pair.Symbol, 100000)

	r := &app.Runner{
		P:         p,
		Anchor:    0,
		Down:      pair.Thresholds.DownPctBuy,
		Up:        pair.Thresholds.UpPctSell,
		BuyRatio:  pair.Sizing.BuyCashRatio,
		SellRatio: pair.Sizing.SellAssetRatio,
		Symbol:    pair.Symbol,
		Feed:      feed,
	}

	r.Start()
}
