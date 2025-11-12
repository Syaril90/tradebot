package execution

type dry struct{ mid float64 }

func NewDryrun(mid float64) Client { return &dry{mid: mid} }

func (d *dry) PlaceLimit(o Order) (string, error) { return "dry-1", nil }
func (d *dry) Cancel(id string) error             { return nil }
func (d *dry) BestBidAsk(symbol string) (float64, float64, error) {
	return d.mid * 0.999, d.mid * 1.001, nil
}
