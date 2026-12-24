// Package game contains the game engine logic for Snowmageddon.
package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"go.jamescun.com/snowmageddon/db/models"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"
)

var (
	// ErrNotEnoughBalls is returned when a user attempts to throw, but does
	// not have any snowballs to throw.
	ErrNotEnoughBalls = errors.New("not enough balls")

	// ErrCollectCooldown is returned when a user attempts to collect more
	// snowballs during the cooldown period.
	ErrCollectCooldown = errors.New("collect cooldown")

	// ErrNotEnoughCoins is returned when a user attempts to purchase an
	// upgrade, but has not earned enough coins for it.
	ErrNotEnoughCoins = errors.New("not enough coins")

	// ErrNoUpgrades is returned when a user attempts to purchase an upgrade,
	// but they no more upgrades to buy for that configuration.
	ErrNoUpgrades = errors.New("no upgrade available")
)

// Engine implements the game engine logic for Snowmageddon.
type Engine struct {
	cfg configv1.Game
	now func() time.Time // pluggable timestamp for testing.
	rng func(int) int    // pluggable rng for testing.
}

// New initializes a new game [Engine] for Snowmaggeddon based on the given
// configuration.
func New(cfg configv1.Game) *Engine {
	return &Engine{
		cfg: cfg,
		now: time.Now,
		rng: rand.IntN,
	}
}

// Upgrade defines one of the user purchasable upgrades.
type Upgrade int

const (
	// Capacity increments the number of snowballs a user can collect by one.
	Capacity Upgrade = 1 + iota

	// Factor increases the probability of this user hitting another.
	Factor

	// Cooldown decreases the time between collecting snowballs.
	Cooldown
)

// NewUpgrade initializes a new [Upgrade] from it's string equivalent, or -1
// if unknown.
func NewUpgrade(s string) Upgrade {
	switch s {
	case "capacity":
		return Capacity
	case "factor":
		return Factor
	case "cooldown":
		return Cooldown

	default:
		return -1
	}
}

func (u Upgrade) String() string {
	switch u {
	case Capacity:
		return "capacity"
	case Factor:
		return "factor"
	case Cooldown:
		return "cooldown"

	default:
		return "unknown"
	}
}

// Buy is called to purchase an upgraded configuration for a user, if they have
// enough coins accrued and have not maxed out that configuration.
//
// If the given user model will be updated with the new configuration and coin
// count, if applicable.
//
// If the user does not have enough coins for the upgrade, [ErrNotEnoughCoins]
// is returned. If the user has maxed out that configuration, [ErrNoUpgrades]
// is returned.
func (e *Engine) Buy(user *models.User, upgrade Upgrade) error {
	switch upgrade {
	case Capacity:
		if user.Capacity >= e.cfg.Capacity.Maximum {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Capacity.Cost {
			return ErrNotEnoughCoins
		}

		user.Capacity++
		user.Coins -= e.cfg.Capacity.Cost

	case Factor:
		if user.Factor >= e.cfg.Factor.Upgrades {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Factor.Cost {
			return ErrNotEnoughCoins
		}

		user.Factor++
		user.Coins -= e.cfg.Factor.Cost

	case Cooldown:
		if user.Cooldown >= e.cfg.Cooldown.Upgrades() {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Cooldown.Cost {
			return ErrNotEnoughCoins
		}

		user.Cooldown++
		user.Coins -= e.cfg.Cooldown.Cost

	default:
		return fmt.Errorf("unknown upgrade %s (%d)", upgrade, upgrade)
	}

	return nil
}

// Collect is called to collect more snowballs for a user, up to their
// configured capacity. If the user already has snowballs, but is outside their
// cooldown period and has capacity, the existing count will be incremented.
//
// The given user model will be updated with the collected snowballs and an
// updated collection timestamp, if applicable.
//
// If the user is still in their cooldown period, [ErrCollectCooldown] is
// returned.
func (e *Engine) Collect(user *models.User) error {
	if user.Balls == user.Capacity {
		// user already has all the snowballs they can collect.
		user.CollectAt = new(e.now())
		return nil
	}

	// calculate cooldown duration remaining, if any.
	var remaining time.Duration
	if user.CollectAt != nil {
		// calculate cooldown from base minus purchases upgrade steps.
		cooldown := e.cfg.Cooldown.Base - (e.cfg.Cooldown.Step * user.Cooldown)

		if cooldown > 0 {
			// ensure cooldown is never negative after a configuration change.
			elapsed := user.CollectAt.Add(time.Duration(cooldown) * time.Second)
			remaining = elapsed.Sub(e.now())
		}
	}

	if remaining > 0 {
		// user is still within their cooldown period.

		if user.Balls != 0 {
			// user still has balls to throw, silently ignore.
			user.CollectAt = new(e.now())
			return nil
		}

		return ErrCollectCooldown
	}

	// collect 1 - capacity to increment count.
	collect := e.rng(user.Capacity) + 1

	user.Balls += collect
	if user.Balls > user.Capacity {
		// ensure snowball count doesn't exceed capacity.
		user.Balls = user.Capacity
	}

	user.CollectAt = new(e.now())

	return nil
}

// ThrowResult contains the hit or miss resulting from a user throw request.
type ThrowResult struct {
	// Source is the source user of the throw.
	Source *models.User

	// Target is the target user of the trow.
	Target *models.User

	// Hit is true if the throw was successful.
	Hit bool

	// Critical is true if a successful hit is considered critical.
	Critical bool

	// Coins is the number of coins awarded after a hit, if any.
	Coins int

	// Message is the randomly selected message to display after the hit or
	// miss, if configured.
	Message string
}

// Throw is called to throw a snowball from the source user at the target user,
// returning the result of the throw.
//
// The given source and target user models will have their snowball count, hit,
// hits and misses updated respectively.
//
// If the user does not have enough snowballs to throw, [ErrNotEnoughBalls] is
// returned.
func (e *Engine) Throw(source, target *models.User) (*ThrowResult, error) {
	if source.Balls < 1 {
		return nil, ErrNotEnoughBalls
	}

	source.Balls--

	res := &ThrowResult{
		Source: source,
		Target: target,
		Hit:    e.hit(source),
	}

	if res.Hit {
		res.Critical = e.rng(e.cfg.Crits) == (e.cfg.Crits - 1)
		if res.Critical {
			// award configured coins for a critical hit.
			res.Coins = e.cfg.Awards.Critical
		} else {
			// award 1 - configured maximum coins for a normal hit.
			res.Coins = e.rng(e.cfg.Awards.Maximum) + 1
		}

		// increment source user stats.
		source.Hits++
		source.Coins += res.Coins

		// increment target user stats.
		target.Hit++

		// set random hit message, or default if not configured.
		res.Message = randomString(e.rng, e.cfg.Messages.Hit, "got it right in the face!")
	} else {
		// increment source user stats.
		source.Misses++

		// set random miss message, or default if not configured.
		res.Message = randomString(e.rng, e.cfg.Messages.Miss, "dodged it, better luck next time!")
	}

	return res, nil
}

// UserDefaults applies the default configuration to a user model that is being
// created based on the game configuration.
func (e *Engine) UserDefaults(user *models.User) *models.User {
	if e.cfg.Capacity.Base > user.Capacity {
		// apply default capacity to user if not set or base increased.
		user.Capacity = e.cfg.Capacity.Base
	}

	return user
}

// hit returns true if the attempted throw is a successful hit, based on the
// game and users current configuration.
func (e *Engine) hit(user *models.User) bool {
	// upgradable increment above lower bound, up to upper bound.
	factor := (e.cfg.Factor.Upper - e.cfg.Factor.Lower) / e.cfg.Factor.Upgrades

	// lower bound plus upgraded hit factor to compare to random number.
	target := e.cfg.Factor.Lower + (factor * user.Factor)

	n := e.rng(100)

	return n < target
}

// randomString returns a random string from a slice of values, or a default
// value if the slice is not set, using the given rng function.
func randomString(rng func(int) int, values []string, defaultValue string) string {
	if len(values) == 0 {
		return defaultValue
	} else if len(values) == 1 {
		return values[0]
	}

	return values[rng(len(values))]
}
