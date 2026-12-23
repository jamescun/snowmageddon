package models

import (
	"math/rand/v2"
	"testing"
)

func TestHit(t *testing.T) {
	// initialize random number generator with predicable outputs.
	rng := rand.New(rand.NewChaCha8([32]byte{}))

	tests := []struct {
		user, lower, upper, upgrades int
		expected                     bool
	}{
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, true},
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, true},
		{0, 30, 70, 5, false},
		{0, 30, 70, 5, true},
		{0, 30, 70, 5, false},

		{1, 30, 70, 5, false},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, true},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, true},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, false},
		{1, 30, 70, 5, true},

		{2, 30, 70, 5, true},
		{2, 30, 70, 5, false},
		{2, 30, 70, 5, true},
		{2, 30, 70, 5, true},
		{2, 30, 70, 5, true},
		{2, 30, 70, 5, false},
		{2, 30, 70, 5, false},
		{2, 30, 70, 5, false},
		{2, 30, 70, 5, false},
		{2, 30, 70, 5, true},

		{3, 30, 70, 5, false},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, false},
		{3, 30, 70, 5, false},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, true},
		{3, 30, 70, 5, false},

		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, true},
		{4, 30, 70, 5, false},

		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, false},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
		{5, 30, 70, 5, true},
	}

	for i, test := range tests {
		target := hit(rng.IntN, test.lower, test.upper, test.upgrades, test.user)

		if test.expected != target {
			t.Errorf(
				"%d: expected hit %t, got %t (user=%d, bounds=%d-%d, upgrades=%d)",
				i, test.expected, target, test.user, test.lower, test.upper, test.upgrades,
			)
		}
	}
}
