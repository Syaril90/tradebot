package execution

type Side string

const (
	Buy  Side = "BUY"
	Sell Side = "SELL"
)

type Order struct {
	Symbol   string
	Side     Side
	Price    float64
	Qty      float64
	PostOnly bool
}

type Fill struct {
	Price float64
	Qty   float64
}

type Client interface {
	PlaceLimit(o Order) (id string, err error)
	Cancel(id string) error
	BestBidAsk(symbol string) (bid, ask float64, err error)
}
