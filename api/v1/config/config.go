// Package configv1 contains the configuration structures used to run the
// Discord bot.
package configv1

import (
	"encoding/json/v2"
	"fmt"
	"os"
)

// Config is the outermost configuration structure used by the bot.
type Config struct {
	// DB is the URL-formatted connection string for the PostgreSQL database.
	DB string `json:"db"`

	// Discord configures the session with the Discord API.
	Discord Discord `json:"discord"`

	// Game configures gameplay progression, such as cooldown and hit factor.
	Game Game `json:"game"`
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
	// Cooldown configures the duration between user attempts to collect more
	// snowballs, in seconds.
	//
	// If not set, 30 is the default.
	Cooldown int `json:"cooldown"`

	// Capacity configures the initial and upgraded capacity for users.
	Capacity Capacity `json:"capacity"`

	// Factor configures the randomness of hits between users.
	Factor Factor `json:"factor"`
}

// WithDefaults returns [Game] where zero values have their respective default
// value set.
func (g Game) WithDefaults() Game {
	if g.Cooldown == 0 {
		g.Cooldown = 30
	}

	g.Capacity = g.Capacity.WithDefaults()
	g.Factor = g.Factor.WithDefaults()

	return g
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

// WithDefaults returns [Capacity] where zero values have their respective
// default value set.
func (c Capacity) WithDefaults() Capacity {
	if c.Base == 0 {
		c.Base = 3
	}

	if c.Cost == 0 {
		c.Cost = 10
	}

	if c.Maximum == 0 {
		c.Maximum = 8
	}

	return c
}

// Factor configures the randomness of hits between users.
//
// The hit factor is:
//
//	(Base + (Upgrade * user factor)) / ((Base * 2) + (Upgrades * MaxUpgrades)).
type Factor struct {
	// Base is the minimum randomness value that all users receive before
	// upgrades.
	//
	// If not set, 25 is the default.
	Base int `json:"base,omitzero"`

	// Cost is how many coins are required to purchase an upgraded factor.
	//
	// If not set, 20 is the default.
	Cost int `json:"cost,omitzero"`

	// Upgrade is the increase in randomness that each upgrade purchased by the
	// user.
	//
	// If not set, 25 is the default.
	Upgrade int `json:"upgrade,omitzero"`

	// Maximum is the maximum number of factor upgrades a user can buy with
	// their coins.
	//
	// If not set, 5 is the default.
	Maximum int `json:"maximum,omitzero"`
}

// WithDefaults returns [Factor] where zero values have their respective
// default value set.
func (f Factor) WithDefaults() Factor {
	if f.Base == 0 {
		f.Base = 25
	}

	if f.Cost == 0 {
		f.Cost = 20
	}

	if f.Upgrade == 0 {
		f.Upgrade = 25
	}

	if f.Maximum == 0 {
		f.Maximum = 5
	}

	return f
}
