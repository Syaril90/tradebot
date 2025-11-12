package app

import (
	"log"

	"github.com/Syaril90/tradebot/internal/adapters/marketdata"
	"github.com/Syaril90/tradebot/internal/domain"
)

type Runner struct {
	P         *domain.Portfolio
	Anchor    float64
	Down      float64
	Up        float64
	BuyRatio  float64
	SellRatio float64
	Symbol    string
	Feed      marketdata.Provider
}

func (r *Runner) Start() {
	updates := r.Feed.Run()
	for u := range updates {
		if r.Anchor == 0 {
			r.Anchor = u.Price
		}
		dec := domain.Decide(domain.DecisionInputs{AnchorPrice: r.Anchor, CurrentPrice: u.Price, DownPctBuy: r.Down, UpPctSell: r.Up})

		switch dec.Side {
		case domain.Buy:
			buyMYR := r.P.CashMYR * r.BuyRatio
			if buyMYR > 0 {
				qty := buyMYR / u.Price
				r.P.ApplyBuy(u.Price, qty)
				r.Anchor = u.Price
				log.Printf("BUY %.8f @ %.2f cash=%.2f btc=%.8f val=%.2f", qty, u.Price, r.P.CashMYR, r.P.BTCQty, r.P.Value(u.Price))
			}
		case domain.Sell:
			sellQty := r.P.BTCQty * r.SellRatio
			if sellQty > 0 {
				r.P.ApplySell(u.Price, sellQty)
				r.Anchor = u.Price
				log.Printf("SELL %.8f @ %.2f cash=%.2f btc=%.8f val=%.2f (realized=%.2f)", sellQty, u.Price, r.P.CashMYR, r.P.BTCQty, r.P.Value(u.Price), r.P.RealizedPLMYR)
			}
		default:
			// hold
		}
	}
}
