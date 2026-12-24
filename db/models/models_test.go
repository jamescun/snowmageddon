package models

import (
	"testing"
)

func TestUser(t *testing.T) {
	t.Run("HitRate", func(t *testing.T) {
		tests := []struct {
			hits     int
			misses   int
			expected float64
		}{
			{0, 0, 0},
			{100, 0, 100},
			{0, 100, 0},
			{100, 100, 50},
		}

		for i, test := range tests {
			user := &User{Hits: test.hits, Misses: test.misses}

			target := user.HitRate()
			if test.expected != target {
				t.Errorf(
					"%d: expected %f, got %f (hits=%d, misses=%d)",
					i, test.expected, target, test.hits, test.misses,
				)
			}
		}
	})

	t.Run("KDR", func(t *testing.T) {
		tests := []struct {
			hits     int
			hit      int
			expected float64
		}{
			{0, 0, 0},
			{100, 0, 100},
			{0, 100, 0},
			{100, 100, 50},
		}

		for i, test := range tests {
			user := &User{Hits: test.hits, Hit: test.hit}

			target := user.KDR()
			if test.expected != target {
				t.Errorf(
					"%d: expected %f, got %f (hits=%d, hit=%d)",
					i, test.expected, target, test.hits, test.hit,
				)
			}
		}
	})
}
