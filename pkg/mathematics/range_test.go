package mathematics

import (
	"testing"
)

// rangeFunc defines the testing for func
func rangeFunc(
	t *testing.T,
	r *Range,
	data float64,
	shouldIn bool,
) {
	inRange := r.InRange(
		data,
	)
	if inRange != shouldIn {
		if shouldIn {
			t.Fatalf(
				"expected %f to be in range",
				data,
			)
		} else {
			t.Fatalf(
				"expected %f not to be in range",
				data,
			)
		}
	}
}

// TestInRange tests whether a data is in range of testing
func TestInRange(t *testing.T) {
	t.Parallel()
	testRange := DefineRange(
		0.0,
		1.0,
	)
	rangeFunc(
		t,
		testRange,
		0.5,
		true,
	)
	rangeFunc(
		t,
		testRange,
		1.0,
		true,
	)
	rangeFunc(
		t,
		testRange,
		0.0,
		true,
	)
	rangeFunc(
		t,
		testRange,
		-1.0,
		false,
	)
	rangeFunc(
		t,
		testRange,
		2.0,
		false,
	)
}
