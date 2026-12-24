// Package models contains the Go equivalents of the database structures.
package models

import (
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

	// Cooldown is the number of step decrements in cooldown time the user has
	// upgraded.
	Cooldown int `db:"cooldown"`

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

// HitRate returns the ratio of hits to misses expressed as a percentage, if
// the user has not thrown yet, zero is returned.
func (u *User) HitRate() float64 {
	if u.Hits == 0 && u.Misses == 0 {
		return 0
	}

	return float64(u.Hits) / (float64(u.Hits) + float64(u.Misses)) * 100
}

// KDR returns the ratio of hits to being hit (kill death ratio) expressed as a
// percentage, if the user has not thrown yet, zero is returned.
func (u *User) KDR() float64 {
	if u.Hits == 0 && u.Hit == 0 {
		return 0
	}

	return float64(u.Hits) / (float64(u.Hits) + float64(u.Hit)) * 100
}

// GetCooldown returns the cooldown required for this user for the configured
// base time period and step, in seconds.
func (u *User) GetCooldown(base, step int) int {
	return base - (step * u.Cooldown)
}

// LastCollected returns the duration of time since the last snowball
// collection, or zero if the user has not collected.
func (u *User) LastCollected() time.Duration {
	if u.CollectAt == nil {
		return 0
	}

	return time.Since(*u.CollectAt)
}
