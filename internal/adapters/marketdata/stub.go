package marketdata

import "time"

type stub struct {
	symbol string
	start  float64
}

func NewStub(symbol string, start float64) Provider { return &stub{symbol: symbol, start: start} }

func (s *stub) Run() <-chan PriceUpdate {
	ch := make(chan PriceUpdate)
	go func() {
		price := s.start
		for i := 0; i < 100000; i++ {
			ch <- PriceUpdate{Symbol: s.symbol, Price: price}
			time.Sleep(200 * time.Millisecond)
			if i%20 < 10 {
				price *= 0.999
			} else {
				price *= 1.001
			}
		}
		close(ch)
	}()
	return ch
}

func (s *stub) Close() error { return nil }
