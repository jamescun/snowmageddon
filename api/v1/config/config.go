// Package configv1 contains the configuration structures used to run the
// Discord bot.
package configv1

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"time"
)

// Config is the outermost configuration structure used by the bot.
type Config struct {
	// DB is the URL-formatted connection string for the PostgreSQL database.
	DB string `json:"db"`

	// Discord configures the session with the Discord API.
	Discord Discord `json:"discord"`

	// Game configures gameplay progression, such as cooldown and hit factor.
	Game Game `json:"game"`

	// Theme configures the text shown to users who interact with the bot,
	// allowing for seasonal themes to be applied.
	Theme Theme `json:"theme"`
}

// Read unmarshals a JSON [Config] file from the given path.
func Read(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open config file: %w", err)
	}
	defer file.Close()

	cfg := new(Config)

	err = json.UnmarshalRead(file, cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid json config: %w", err)
	}

	return cfg, nil
}

// Discord configures the session with the Discord API.
type Discord struct {
	// AppID is the unique identifier for this bot.
	AppID string `json:"appID"`

	// Token is the secret authentication token for the API.
	Token string `json:"token"`
}

// Game configures gameplay progression, such as cooldown and hit factor.
type Game struct {
	// FreeThrow enables the user to input their own item to be thrown,
	// otherwise the configured theme item will be thrown.
	FreeThrow bool `json:"freeThrow"`

	// Cooldown configures the delay between snowball collections.
	Cooldown Cooldown `json:"cooldown"`

	// Capacity configures the initial and upgraded capacity for users.
	Capacity Capacity `json:"capacity"`

	// Factor configures the randomness of hits between users.
	Factor Factor `json:"factor"`

	// Modifier configures the additional throw modifiers available to the
	// user.
	Modifier Modifier `json:"modifier"`

	// Awards configures the coins awards to a user after a successful hit.
	Awards Awards `json:"awards"`
}

// Cooldown configures the delay between snowball collections.
type Cooldown struct {
	// Base is the starting value for the cooldown, in seconds.
	//
	// If not set, 30s is the default.
	Base int `json:"base,omitzero"`

	// Step is the decrement each upgrade purchases, in seconds. The maximum
	// number of upgrades is Base / Step.
	//
	// If not set, 5s is the default.
	Step int `json:"step,omitzero"`

	// Cost is how many coins are required to purchase a decreased cooldown.
	//
	// If not set, 10 is the default.
	Cost int `json:"cost,omitzero"`
}

// GetBase returns the base cooldown if configured, or the default value.
func (c Cooldown) GetBase() time.Duration {
	if c.Base == 0 {
		return 30 * time.Second
	}

	return time.Duration(c.Base) * time.Second
}

// GetStep returns the decrement each upgrade purchases if configured, or the
// default value.
func (c Cooldown) GetStep() time.Duration {
	if c.Step == 0 {
		return 5 * time.Second
	}

	return time.Duration(c.Step) * time.Second
}

// GetCost returns how many coins are required to purchase a decreased cooldown
// if configured, or the default value.
func (c Cooldown) GetCost() int {
	if c.Cost == 0 {
		return 10
	}

	return c.Cost
}

// GetUpgrades returns the number of possible cooldown upgrades based on the
// configured base and step.
func (c Cooldown) GetUpgrades() int {
	return c.Base / c.Step
}

// Capacity configures the initial and upgraded capacity for users.
//
// Each upgrade increases capacity by 1.
type Capacity struct {
	// Base is the capacity that all users start with.
	//
	// If not set, 3 is the default.
	Base int `json:"base,omitzero"`

	// Cost is how many coins are required to purchase an upgraded capacity.
	//
	// If not set, 10 is the default.
	Cost int `json:"cost,omitzero"`

	// Maximum is the maximum capacity a user can upgrade to.
	//
	// If not set, 8 is the default.
	Maximum int `json:"maximum,omitzero"`
}

// GetBase returns the capacity that all users start with if configured, or the
// default value.
func (c Capacity) GetBase() int {
	if c.Base == 0 {
		return 3
	}

	return c.Base
}

// GetCost returns how many coins are required to purchase an upgraded capacity
// if configured, or the default value.
func (c Capacity) GetCost() int {
	if c.Cost == 0 {
		return 10
	}

	return c.Cost
}

// GetMaximum returns the maximum capacity a user can upgrade to if configured,
// or the default value.
func (c Capacity) GetMaximum() int {
	if c.Maximum == 0 {
		return 8
	}

	return c.Maximum
}

// GetUpgrades returns the maximum number of upgrades the user can purchase,
// based on the configured base and maximum.
func (c Capacity) GetUpgrades() int {
	return c.GetMaximum() - c.GetBase()
}

// Factor configures the randomness of hits between users.
//
// The hit factor is:
//
//	Lower + ((Upper - Lower) * user factor) / 100
type Factor struct {
	// Lower is the lower bound of the randomness used to calculate a hit,
	// expressed as a percentage out of 100.
	//
	// If not set, 30% is the default.
	Lower int `json:"lower,omitzero"`

	// Upper is the upper bound of the randomness used to calculate a hit when
	// the user has purchased an upgraded factor, expressed as a percentage out
	// of 100.
	//
	// If not set, 70% is the default.
	Upper int `json:"upper,omitzero"`

	// Cost is how many coins are required to purchase an upgraded factor.
	//
	// If not set, 20 is the default.
	Cost int `json:"cost,omitzero"`

	// Upgrades is the maximum number of upgrades a user can purchase with
	// their coins.
	//
	// If not set, 5 is the default.
	Upgrades int `json:"upgrades,omitzero"`

	// Critical configures the 1/n critical hit factor.
	//
	// If not set, 10 is the default.
	Critical int `json:"critical,omitempty"`
}

// GetLower returns the lower bound of the randomness used to calculate a hit
// if configured, or the default value.
func (f Factor) GetLower() int {
	if f.Lower == 0 {
		return 30
	}

	return f.Lower
}

// GetUpper returns the upper bound of the randomness used to calculate a hit
// when the user has purchased an upgraded factor if configured, or the default
// value.
func (f Factor) GetUpper() int {
	if f.Upper == 0 {
		return 70
	}

	return f.Upper
}

// GetCost returns how many coins are required to purchase an upgraded factor
// if configured, or the default value.
func (f Factor) GetCost() int {
	if f.Cost != 0 {
		return 20
	}

	return f.Cost
}

// GetUpgrades returns the maximum number of upgrades a user can purchase with
// their coins if configured, or the default value.
func (f Factor) GetUpgrades() int {
	if f.Upgrades == 0 {
		return 5
	}

	return f.Upgrades
}

// GetCritical returns the 1/n critical hit factor if configure, or the default
// value.
func (f Factor) GetCritical() int {
	if f.Critical == 0 {
		return 10
	}

	return f.Critical
}

// Modifier configures the additional throw modifiers available to the user.
type Modifier struct {
	// Base are how many modifiers are available by default to a user,
	// expressed as a percentage.
	//
	// If not set, 30% is the default.
	Base int `json:"base,omitzero"`

	// Upgrades are how many upgrades should be made available for purchase.
	// Each upgrade is a percentage of the remaining modifiers above the
	// configured base.
	//
	// If not set, 5 is the default.
	Upgrades int `json:"upgrades,omitzero"`

	// Cost is how many coins are required to purchase additional modifiers.
	//
	// If not set, 5 is the default.
	Cost int `json:"cost,omitzero"`
}

// GetBase returns how many modifiers are available by default to a user,
// expressed as a percentage if configure, or the default value.
func (m Modifier) GetBase() int {
	if m.Base == 0 {
		return 30
	}

	return m.Base
}

// GetUpgrades returns how many upgrades should be made available for purchase
// if configured, or the default value.
func (m Modifier) GetUpgrades() int {
	if m.Upgrades == 0 {
		return 5
	}

	return m.Upgrades
}

// GetCost returns how many coins are required to purchase additional modifiers
// if configured, or the default value.
func (m Modifier) GetCost() int {
	if m.Cost == 0 {
		return 5
	}

	return m.Cost
}

// Awards configures the coins awards to a user after a successful hit.
type Awards struct {
	// Maximum configures the maximum number of coins awarded randomly after a
	// successful hit.
	//
	// If not set, 3 is the default.
	Maximum int `json:"maximum,omitzero"`

	// Critical configures the number of coins to award when a successful hit
	// is randomly selected as critical.
	//
	// If not set, 10 is the default.
	Critical int `json:"critical,omitzero"`
}

// GetMaximum returns the maximum number of coins awarded randomly after a
// successful hit if configured, or the default value.
func (a Awards) GetMaximum() int {
	if a.Maximum == 0 {
		return 3
	}

	return a.Maximum
}

// GetCritical returns the number of coins to award when a successful hit is
// randomly selected as critical if configured, or the default value.
func (a Awards) GetCritical() int {
	if a.Critical == 0 {
		return 10
	}

	return a.Critical
}
