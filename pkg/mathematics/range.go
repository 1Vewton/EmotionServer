package mathematics

// Range defines the range of data
//go:generate go tool msgp
type Range struct {
	MaxVal float64
	MinVal float64
}

// DefineRange defines a range
func DefineRange(
	minVal float64,
	maxVal float64,
) *Range {
	return &Range{
		MaxVal: maxVal,
		MinVal: minVal,
	}
}

// InRange checks if a data is in range
func (r *Range) InRange(
	data float64,
) bool {
	return r.MinVal <= data && r.MaxVal >= data
}
