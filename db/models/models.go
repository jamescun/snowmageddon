// Package models contains the Go equivalents of the database structures.
package models

import (
	"math/rand/v2"
	"time"
	"uuid"
)

// User represents a single Discord user who has interacted with the bot.
type User struct {
	// ID is the internal reference for this user.
	ID uuid.UUID `db:"id"`

	// GuildID is the unique stable identifier for Discord server.
	GuildID string `db:"guild_id"`

	// UserID is the unique stable identifier assigned by Discord.
	UserID string `db:"user_id"`

	// UserName is the user-specified name for themselves.
	UserName string `db:"user_name"`

	// Balls are the current number of snowballs the user can throw, cannot
	// exceed capacity.
	Balls int `db:"balls"`

	// Capacity are the maximum number of snowballs the user can collect.
	Capacity int `db:"capacity"`

	// Factor controls the hit factor of the random number generator.
	Factor int `db:"factor"`

	// Hit are the total number of hits this user has received.
	Hit int `db:"hit"`

	// Hits are the total number of hits this user has successfully thrown.
	Hits int `db:"hits"`

	// Misses are the total number of missed throws from the user.
	Misses int `db:"misses"`

	// Coins are randomly allocated after hits to buy upgrades.
	Coins int `db:"coins"`

	// CreatedAt is when the first was first created.
	CreatedAt time.Time `db:"created_at"`

	// UpdatedAt is the last configuration applied to the user.
	UpdatedAt time.Time `db:"updated_at"`

	// CollectAt is the timestamp of the last snowball collection, it will be
	// nil if the user has not collected yet.
	CollectAt *time.Time `db:"collect_at"`

	// DeletedAt is not-nil when the user has deleted their profile.
	DeletedAt *time.Time `db:"deleted_at"`
}

// Collect applies a random increment to the number of snowballs a user has up
// to the users configured capacity.
func (u *User) Collect() {
	if u.Balls == u.Capacity {
		// user has already collected their maximum capacity.
		return
	}

	inc := rand.N(u.Capacity + 1)
	if inc == 0 {
		// ensure the user always gets at least one.
		inc = 1
	}

	u.Balls += inc
	if u.Balls > u.Capacity {
		// ensure count doesn't exceed capacity.
		u.Balls = u.Capacity
	}

	u.CollectAt = new(time.Now())
}

// NextCollect returns the time interval before the user can collect more
// snowballs, using the specified cooldown.
func (u *User) NextCollect(cooldown time.Duration) time.Duration {
	if u.CollectAt == nil {
		return 0
	}

	return time.Until(u.CollectAt.Add(cooldown))
}

// Throw randomly determines if a snowball thrown by this user is a hit based
// on their current factor and available upgrades, between a lower and upper
// bound expressed as a percentage out of 100.
//
// crits configures the 1/n factor for critical hits after a successful throw.
//
// If the throw is a miss, zero is returned.
//
// It also decrements their remaining snowball count, and increments the coins
// and hits count or increments the misses count.
func (u *User) Throw(lower, upper, upgrades, crits int) int {
	u.Balls--
	if u.Balls < 0 {
		// prevent decrementing below zero.
		u.Balls = 0
	}

	if hit(rand.IntN, lower, upper, upgrades, u.Factor) {
		award := rand.IntN(4)
		if award == 0 {
			// ensure user is always awarded at least 1.
			award = 1
		}

		if rand.IntN(crits) == (crits - 1) {
			// award a critical hit 1/n times.
			award = 10
		}

		u.Hits++
		u.Coins += award
		return award
	}

	u.Misses++
	return 0
}

// hit calculates the success of a throw based on a lower and upper bound,
// expressed as a percentage out of 100, with increased probability configured
// by a users upgraded hit factor.
//
// rng should be a goroutine-safe randomness source.
func hit(rng func(int) int, lower, upper, upgrades, user int) bool {
	// incrementing unit between lower and upper bounds.
	factor := (upper - lower) / upgrades

	// lower bound plus upgraded factor.
	target := lower + (factor * user)

	n := rng(100)

	return n < target
}
