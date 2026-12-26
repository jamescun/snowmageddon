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
	cfg   configv1.Game
	theme configv1.Theme
	now   func() time.Time // pluggable timestamp for testing.
	rng   func(int) int    // pluggable rng for testing.
}

// New initializes a new game [Engine] for Snowmaggeddon based on the given
// configuration.
func New(cfg configv1.Game, theme configv1.Theme) *Engine {
	return &Engine{
		cfg:   cfg,
		theme: theme,
		now:   time.Now,
		rng:   rand.IntN,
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

	// Modifier unlocks additional throw adjective modifiers.
	Modifier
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
	case "modifier":
		return Modifier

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
	case Modifier:
		return "modifier"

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
		if user.Capacity >= e.cfg.Capacity.GetUpgrades() {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Capacity.GetCost() {
			return ErrNotEnoughCoins
		}

		user.Capacity++
		user.Coins -= e.cfg.Capacity.GetCost()

	case Factor:
		if user.Factor >= e.cfg.Factor.GetUpgrades() {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Factor.GetCost() {
			return ErrNotEnoughCoins
		}

		user.Factor++
		user.Coins -= e.cfg.Factor.GetCost()

	case Cooldown:
		if user.Cooldown >= e.cfg.Cooldown.GetUpgrades() {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Cooldown.GetCost() {
			return ErrNotEnoughCoins
		}

		user.Cooldown++
		user.Coins -= e.cfg.Cooldown.GetCost()

	case Modifier:
		if user.Modifier >= e.cfg.Modifier.GetUpgrades() {
			return ErrNoUpgrades
		} else if user.Coins < e.cfg.Modifier.GetCost() {
			return ErrNotEnoughCoins
		}

		user.Modifier++
		user.Coins -= e.cfg.Modifier.GetCost()

	default:
		return fmt.Errorf("unknown upgrade %s (%d)", upgrade, upgrade)
	}

	return nil
}

// CollectResult contains the result of a user collecting more snowballs.
type CollectResult struct {
	// Balls is the number of snowballs collected, if any.
	Balls int

	// Capacity is the total number of snowballs a user can collect.
	Capacity int

	// Cooldown is the total cooldown period for this user based on game and
	// their current configuration.
	Cooldown time.Duration

	// Remaining is the remaining period of the cooldown before the user can
	// collect again.
	Remaining time.Duration
}

// Collect is called to collect more snowballs for a user, up to their
// configured capacity. If the user already has snowballs, but is outside their
// cooldown period and has capacity, the existing count will be incremented.
//
// The given user model will be updated with the collected snowballs and an
// updated collection timestamp, if applicable.
//
// If the user is still in their cooldown period, [ErrCollectCooldown] is
// returned along with [CollectResult] with the remaining cooldown.
func (e *Engine) Collect(user *models.User) (*CollectResult, error) {
	res := &CollectResult{
		Balls:    user.Balls,
		Capacity: e.cfg.Capacity.GetBase() + user.Capacity,
		Cooldown: e.cfg.Cooldown.GetBase() - (e.cfg.Cooldown.GetStep() * time.Duration(user.Cooldown)),
	}

	// calculate remaining time if user has collected before and if below their
	// configured cooldown time.
	if user.CollectAt != nil {
		since := e.now().Sub(*user.CollectAt)
		if since < res.Cooldown {
			res.Remaining = res.Cooldown - since
		}
	}

	if res.Remaining != 0 {
		// user is still within their cooldown period.
		return res, ErrCollectCooldown
	}

	if res.Balls == res.Capacity {
		// user already has all the snowballs they can collect.
		return res, nil
	}

	// collect 1 - capacity to increment count.
	collect := e.rng(res.Capacity) + 1

	res.Balls += collect
	if res.Balls > res.Capacity {
		// ensure snowball count doesn't exceed capacity.
		res.Balls = res.Capacity
	}

	res.Remaining = res.Cooldown

	user.Balls = res.Balls
	user.CollectAt = new(e.now())

	return res, nil
}

// ThrowResult contains the hit or miss resulting from a user throw request.
type ThrowResult struct {
	// Source is the source user of the throw.
	Source *models.User

	// Target is the target user of the trow.
	Target *models.User

	// Item are the configured text variants of the item being thrown.
	Item configv1.Text

	// Hit is true if the throw was successful.
	Hit bool

	// Critical is true if a successful hit is considered critical.
	Critical bool

	// Coins is the number of coins awarded after a hit, if any.
	Coins int

	// Modifier is the randomly selected adjective to be applied for the throw.
	Modifier string

	// Message is the randomly selected message to display after the hit or
	// miss, if configured.
	Message string
}

// Throw is called to throw a snowball from the source user at the target user,
// returning the result of the throw. Item may optionally be set when the game
// is configured for free throw.
//
// The given source and target user models will have their snowball count, hit,
// hits and misses updated respectively.
//
// If the user does not have enough snowballs to throw, [ErrNotEnoughBalls] is
// returned.
func (e *Engine) Throw(source, target *models.User, item string) (*ThrowResult, error) {
	if source.Balls < 1 {
		return nil, ErrNotEnoughBalls
	}

	source.Balls--

	res := &ThrowResult{
		Source:   source,
		Target:   target,
		Item:     e.theme.Item,
		Hit:      e.hit(source),
		Modifier: e.modifier(source),
	}

	// configure the item being thrown when free throw is configured.
	if item == "" {
		res.Item = e.theme.Item
	} else {
		res.Item = configv1.Text{Text: item}
	}

	if res.Hit {
		res.Critical = e.rng(e.cfg.Factor.GetCritical()) == (e.cfg.Factor.GetCritical() - 1)
		if res.Critical {
			// award configured coins for a critical hit.
			res.Coins = e.cfg.Awards.GetCritical()
		} else {
			// award 1 - configured maximum coins for a normal hit.
			res.Coins = e.rng(e.cfg.Awards.GetMaximum()) + 1
		}

		// increment source user stats.
		source.Hits++
		source.Coins += res.Coins

		// increment target user stats.
		target.Hit++

		// set random hit message, or default if not configured.
		res.Message = randomString(e.rng, e.theme.Messages.Hit, "got it right in the face!")
	} else {
		// increment source user stats.
		source.Misses++

		// set random miss message, or default if not configured.
		res.Message = randomString(e.rng, e.theme.Messages.Miss, "dodged it, better luck next time!")
	}

	return res, nil
}

// hit returns true if the attempted throw is a successful hit, based on the
// game and users current configuration.
func (e *Engine) hit(user *models.User) bool {
	// upgradable increment above lower bound, up to upper bound.
	factor := (e.cfg.Factor.GetUpper() - e.cfg.Factor.GetLower()) / e.cfg.Factor.GetUpgrades()

	// lower bound plus upgraded hit factor to compare to random number.
	target := e.cfg.Factor.GetLower() + (factor * user.Factor)

	n := e.rng(100)

	return n < target
}

// modifier returns the randomly selected throw modifier based on the game and
// users current configuration.
func (e *Engine) modifier(user *models.User) string {
	switch len(e.theme.Messages.Modifier) {
	case 0:
		return "threw"
	case 1:
		return e.theme.Messages.Modifier[0]

	default:
		unit := float64(len(e.theme.Messages.Modifier)) / 100
		base := unit * float64(e.cfg.Modifier.GetBase())
		step := (unit * (100 - float64(e.cfg.Modifier.GetBase()))) / float64(e.cfg.Modifier.GetUpgrades())

		// ensure limit does not exceed modifiers due to rounding errors.
		limit := min(int(base+(step*float64(user.Modifier))), len(e.theme.Messages.Modifier))

		return randomString(e.rng, e.theme.Messages.Modifier[:limit], "threw")
	}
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
