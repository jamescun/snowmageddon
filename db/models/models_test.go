package models

import (
	"math/rand/v2"
	"testing"
)

func TestHit(t *testing.T) {
	// initialize random number generator with predicable outputs.
	rng := rand.New(rand.NewChaCha8([32]byte{}))

	tests := []struct {
		factor, base, upgrade, maximum int
		expected                       bool
	}{
		{0, 25, 25, 5, false},
		{0, 25, 25, 5, false},
		{0, 25, 25, 5, true},
		{0, 25, 25, 5, false},
		{0, 25, 25, 5, false},

		{1, 25, 25, 5, false},
		{1, 25, 25, 5, true},
		{1, 25, 25, 5, false},
		{1, 25, 25, 5, true},
		{1, 25, 25, 5, false},

		{2, 25, 25, 5, false},
		{2, 25, 25, 5, false},
		{2, 25, 25, 5, false},
		{2, 25, 25, 5, true},
		{2, 25, 25, 5, true},

		{3, 25, 25, 5, true},
		{3, 25, 25, 5, true},
		{3, 25, 25, 5, false},
		{3, 25, 25, 5, false},
		{3, 25, 25, 5, true},

		{4, 25, 25, 5, true},
		{4, 25, 25, 5, true},
		{4, 25, 25, 5, true},
		{4, 25, 25, 5, true},
		{4, 25, 25, 5, true},

		{5, 25, 25, 5, true},
		{5, 25, 25, 5, true},
		{5, 25, 25, 5, true},
		{5, 25, 25, 5, true},
		{5, 25, 25, 5, true},
	}

	for i, test := range tests {
		target := hit(rng.IntN, test.factor, test.base, test.upgrade, test.maximum)

		if test.expected != target {
			t.Errorf(
				"%d: expected hit %t, got %t (factor=%d, base=%d, upgrade=%d, maximum=%d)",
				i, test.expected, target, test.factor, test.base, test.upgrade, test.maximum,
			)
		}
	}
}
