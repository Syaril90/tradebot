package domain

type Portfolio struct {
	CashMYR       float64
	BTCQty        float64
	TotalCostMYR  float64
	RealizedPLMYR float64
}

func NewPortfolio(cashMYR, btcQty, avgBuyPrice float64) *Portfolio {
	p := &Portfolio{CashMYR: cashMYR, BTCQty: btcQty}
	if btcQty > 0 {
		p.TotalCostMYR = btcQty * avgBuyPrice
	}
	return p
}

func (p *Portfolio) AvgBuyPrice() float64 {
	if p.BTCQty == 0 {
		return 0
	}
	return p.TotalCostMYR / p.BTCQty
}

func (p *Portfolio) ApplyBuy(price, qty float64) {
	spent := price * qty
	p.CashMYR -= spent
	p.BTCQty += qty
	p.TotalCostMYR += spent
}

func (p *Portfolio) ApplySell(price, qty float64) {
	if qty <= 0 || qty > p.BTCQty {
		return
	}
	proceeds := price * qty
	avg := p.AvgBuyPrice()
	cost := avg * qty
	p.RealizedPLMYR += (proceeds - cost)
	p.TotalCostMYR -= cost
	p.BTCQty -= qty
	p.CashMYR += proceeds
}

func (p *Portfolio) UnrealizedPL(currentPrice float64) float64 {
	avg := p.AvgBuyPrice()
	if avg == 0 {
		return 0
	}
	return (currentPrice - avg) * p.BTCQty
}

func (p *Portfolio) Value(currentPrice float64) float64 {
	return p.CashMYR + p.BTCQty*currentPrice
}
