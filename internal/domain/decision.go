package domain

import "math"

type Side int

const (
	Hold Side = iota
	Buy
	Sell
)

type DecisionInputs struct {
	AnchorPrice  float64
	CurrentPrice float64
	DownPctBuy   float64
	UpPctSell    float64
}

type Decision struct {
	Side        Side
	Reason      string
	TargetPrice float64
}

func Decide(i DecisionInputs) Decision {
	if i.AnchorPrice <= 0 || i.CurrentPrice <= 0 {
		return Decision{Side: Hold, Reason: "invalid"}
	}
	buyT := i.AnchorPrice * (1 - i.DownPctBuy/100)
	sellT := i.AnchorPrice * (1 + i.UpPctSell/100)
	if i.CurrentPrice <= buyT {
		return Decision{Side: Buy, Reason: "down", TargetPrice: buyT}
	}
	if i.CurrentPrice >= sellT {
		return Decision{Side: Sell, Reason: "up", TargetPrice: sellT}
	}
	return Decision{Side: Hold, Reason: "none", TargetPrice: math.NaN()}
}
