package marketdata

type PriceUpdate struct {
	Symbol string
	Price  float64
}

type Provider interface {
	Run() <-chan PriceUpdate
	Close() error
}
