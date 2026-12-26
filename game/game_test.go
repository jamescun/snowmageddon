package game

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"go.jamescun.com/snowmageddon/db/models"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"

	"github.com/google/go-cmp/cmp"
)

func TestEngine(t *testing.T) {
	// fixed timestamp for duration calculation testing.
	now := time.Date(2026, 12, 24, 14, 39, 0, 0, time.UTC)

	// initialize randomness source with static seed for testing.
	src := rand.NewChaCha8([32]byte{})
	rng := rand.New(src)

	eng := &Engine{
		cfg: configv1.Game{
			Cooldown: configv1.Cooldown{
				Base: 30,
				Step: 5,
				Cost: 10,
			},
			Capacity: configv1.Capacity{
				Base:    3,
				Cost:    10,
				Maximum: 8,
			},
			Factor: configv1.Factor{
				Lower:    30,
				Upper:    70,
				Cost:     20,
				Upgrades: 5,
				Critical: 10,
			},
			Awards: configv1.Awards{
				Maximum:  3,
				Critical: 10,
			},
		},
		theme: configv1.Theme{
			Messages: configv1.Messages{
				Modifier: []string{
					"threw", "lobbed", "chucked", "yeeted", "slung", "fired",
					"hurled", "pitched", "thrust", "bunted", "delivered",
					"punted", "flung", "flipped", "launched",
				},
			},
		},
		now: func() time.Time {
			return now
		},
		rng: rng.IntN,
	}

	t.Run("Buy", func(t *testing.T) {
		tests := []struct {
			desc     string
			user     *models.User
			upgrade  Upgrade
			expected *models.User
			err      error
		}{
			{"Capacity", &models.User{Capacity: 3, Coins: 15}, Capacity, &models.User{Capacity: 4, Coins: 5}, nil},
			{"Capacity/NoCoins", &models.User{}, Capacity, &models.User{}, ErrNotEnoughCoins},
			{"Capacity/NotEnoughCoins", &models.User{Coins: 9}, Capacity, &models.User{Coins: 9}, ErrNotEnoughCoins},
			{"Capacity/NoUpgrades", &models.User{Capacity: 8, Coins: 15}, Capacity, &models.User{Capacity: 8, Coins: 15}, ErrNoUpgrades},
			{"Factor", &models.User{Coins: 25}, Factor, &models.User{Factor: 1, Coins: 5}, nil},
			{"Factor/NoCoins", &models.User{}, Factor, &models.User{}, ErrNotEnoughCoins},
			{"Factor/NotEnoughCoins", &models.User{Coins: 19}, Factor, &models.User{Coins: 19}, ErrNotEnoughCoins},
			{"Factor/NoUpgrades", &models.User{Factor: 5, Coins: 25}, Factor, &models.User{Factor: 5, Coins: 25}, ErrNoUpgrades},
			{"Cooldown", &models.User{Coins: 15}, Cooldown, &models.User{Cooldown: 1, Coins: 5}, nil},
			{"Cooldown/NoCoins", &models.User{}, Cooldown, &models.User{}, ErrNotEnoughCoins},
			{"Cooldown/NotEnoughCoins", &models.User{Coins: 9}, Cooldown, &models.User{Coins: 9}, ErrNotEnoughCoins},
			{"Cooldown/NoUpgrades", &models.User{Cooldown: 6, Coins: 15}, Cooldown, &models.User{Cooldown: 6, Coins: 15}, ErrNoUpgrades},
			{"Modifier", &models.User{Coins: 15}, Modifier, &models.User{Modifier: 1, Coins: 10}, nil},
			{"Modifier/NoCoins", &models.User{}, Modifier, &models.User{}, ErrNotEnoughCoins},
			{"Modifier/NotEnoughCoins", &models.User{Coins: 4}, Modifier, &models.User{Coins: 4}, ErrNotEnoughCoins},
			{"Modifier/NoUpgrades", &models.User{Modifier: 5, Coins: 15}, Modifier, &models.User{Modifier: 5, Coins: 15}, ErrNoUpgrades},
		}

		for _, test := range tests {
			t.Run(test.desc, func(t *testing.T) {
				err := eng.Buy(test.user, test.upgrade)
				if test.err == nil {
					if err != nil {
						t.Fatal("unexpected error:", err)
					}

					if !cmp.Equal(test.expected, test.user) {
						t.Error(cmp.Diff(test.expected, test.user))
					}
				} else {
					if !errors.Is(err, test.err) {
						t.Errorf("expected error:\n%v\ngot:\n%v", test.err, err)
					}
				}
			})
		}
	})

	t.Run("Collect", func(t *testing.T) {
		// reset randomness source between tests.
		src.Seed([32]byte{})

		tests := []struct {
			desc     string
			user     *models.User
			expected *models.User
			result   *CollectResult
			err      error
		}{
			{
				"Collect",
				&models.User{Capacity: 3},
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now)},
				&CollectResult{Balls: 3, Cooldown: 30 * time.Second, Remaining: 30 * time.Second},
				nil,
			},
			{
				"Topup",
				&models.User{Balls: 1, Capacity: 3, CollectAt: new(now.Add(-60 * time.Second))},
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now)},
				&CollectResult{Balls: 3, Cooldown: 30 * time.Second, Remaining: 30 * time.Second},
				nil,
			},
			{
				"Capacity",
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now.Add(-60 * time.Second))},
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now.Add(-60 * time.Second))},
				&CollectResult{Balls: 3, Cooldown: 30 * time.Second},
				nil,
			},
			{
				"Cooldown",
				&models.User{Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&models.User{Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&CollectResult{Cooldown: 30 * time.Second, Remaining: 20 * time.Second},
				ErrCollectCooldown,
			},
			{
				"Cooldown/Capacity",
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&models.User{Balls: 3, Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&CollectResult{Balls: 3, Cooldown: 30 * time.Second, Remaining: 20 * time.Second},
				ErrCollectCooldown,
			},
			{
				"Cooldown/Elapsed",
				&models.User{Capacity: 3, CollectAt: new(now.Add(-60 * time.Second))},
				&models.User{Balls: 1, Capacity: 3, CollectAt: new(now)},
				&CollectResult{Balls: 1, Cooldown: 30 * time.Second, Remaining: 30 * time.Second},
				nil,
			},
			{
				"Cooldown/Balls",
				&models.User{Balls: 1, Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&models.User{Balls: 1, Capacity: 3, CollectAt: new(now.Add(-10 * time.Second))},
				&CollectResult{Balls: 1, Cooldown: 30 * time.Second, Remaining: 20 * time.Second},
				ErrCollectCooldown,
			},
		}

		for _, test := range tests {
			t.Run(test.desc, func(t *testing.T) {
				res, err := eng.Collect(test.user)
				if test.err == nil {
					if err != nil {
						t.Fatal("unexpected error:", err)
					}

					if !cmp.Equal(test.expected, test.user) {
						t.Error(cmp.Diff(test.expected, test.user))
					}
				} else {
					if !errors.Is(err, test.err) {
						t.Errorf("expected error:\n%v\ngot:\n%v", test.err, err)
					}
				}

				if !cmp.Equal(test.result, res) {
					t.Error(cmp.Diff(test.result, res))
				}
			})
		}
	})

	t.Run("Throw", func(t *testing.T) {
		// reset randomness source between tests.
		src.Seed([32]byte{})

		tests := []struct {
			desc     string
			source   *models.User
			target   *models.User
			expected *ThrowResult
			err      error
		}{
			{
				"NotEnoughBalls",
				&models.User{},
				&models.User{},
				nil,
				ErrNotEnoughBalls,
			},
			{
				"Factor/0#1",
				&models.User{Balls: 3},
				&models.User{Balls: 1},
				&ThrowResult{
					Source:   &models.User{Balls: 2, Misses: 1},
					Target:   &models.User{Balls: 1},
					Modifier: "threw",
					Message:  "dodged it, better luck next time!",
				},
				nil,
			},
			{
				"Factor/0#2",
				&models.User{Balls: 3},
				&models.User{Balls: 1},
				&ThrowResult{
					Source:   &models.User{Balls: 2, Misses: 1},
					Target:   &models.User{Balls: 1},
					Modifier: "threw",
					Message:  "dodged it, better luck next time!",
				},
				nil,
			},
			{
				"Factor/0#3",
				&models.User{Balls: 3},
				&models.User{Balls: 1},
				&ThrowResult{
					Source:   &models.User{Balls: 2, Hits: 1, Coins: 3},
					Target:   &models.User{Balls: 1, Hit: 1},
					Hit:      true,
					Coins:    3,
					Modifier: "threw",
					Message:  "got it right in the face!",
				},
				nil,
			},
			{
				"Factor/0#4",
				&models.User{Balls: 3},
				&models.User{Balls: 1},
				&ThrowResult{
					Source:   &models.User{Balls: 2, Misses: 1},
					Target:   &models.User{Balls: 1},
					Modifier: "threw",
					Message:  "dodged it, better luck next time!",
				},
				nil,
			},
			{
				"Factor/0#5",
				&models.User{Balls: 3},
				&models.User{Balls: 1},
				&ThrowResult{
					Source:   &models.User{Balls: 2, Hits: 1, Coins: 1},
					Target:   &models.User{Balls: 1, Hit: 1},
					Hit:      true,
					Coins:    1,
					Modifier: "threw",
					Message:  "got it right in the face!",
				},
				nil,
			},
		}

		for _, test := range tests {
			t.Run(test.desc, func(t *testing.T) {
				target, err := eng.Throw(test.source, test.target)
				if test.err == nil {
					if err != nil {
						t.Fatal("unexpected error:", err)
					}

					if !cmp.Equal(test.expected, target) {
						t.Error(cmp.Diff(test.expected, target))
					}
				} else {
					if !errors.Is(err, test.err) {
						t.Errorf("expected error:\n%v\ngot:\n%v", test.err, err)
					}
				}
			})
		}
	})
}
