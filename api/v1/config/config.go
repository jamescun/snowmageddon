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
	// Cooldown configures the delay between snowball collections.
	Cooldown Cooldown `json:"cooldown"`

	// Crits configures the 1/n critical hit factor.
	//
	// If not set, 10 is the default.
	Crits int `json:"crits,omitzero"`

	// Capacity configures the initial and upgraded capacity for users.
	Capacity Capacity `json:"capacity"`

	// Factor configures the randomness of hits between users.
	Factor Factor `json:"factor"`

	// Awards configures the coins awards to a user after a successful hit.
	Awards Awards `json:"awards"`

	// Messages optionally configures a random message to be displayed after a
	// hit or a miss.
	Messages Messages `json:"messages"`
}

// WithDefaults returns [Game] where zero values have their respective default
// value set.
func (g Game) WithDefaults() Game {
	if g.Crits == 0 {
		g.Crits = 10
	}

	g.Cooldown = g.Cooldown.WithDefaults()
	g.Capacity = g.Capacity.WithDefaults()
	g.Factor = g.Factor.WithDefaults()
	g.Awards = g.Awards.WithDefaults()

	return g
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

// WithDefaults returns [Cooldown] where zero values have their respective
// default value set.
func (c Cooldown) WithDefaults() Cooldown {
	if c.Base == 0 {
		c.Base = 30
	}

	if c.Step == 0 {
		c.Step = 5
	}

	if c.Cost == 0 {
		c.Cost = 10
	}

	return c
}

// Upgrades returns the number of possible cooldown upgrades based on the
// configured base and step.
func (c Cooldown) Upgrades() int {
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
}

// WithDefaults returns [Factor] where zero values have their respective
// default value set.
func (f Factor) WithDefaults() Factor {
	if f.Lower == 0 {
		f.Lower = 30
	}

	if f.Upper == 0 {
		f.Upper = 70
	}

	if f.Cost == 0 {
		f.Cost = 20
	}

	if f.Upgrades == 0 {
		f.Upgrades = 5
	}

	return f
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

// WithDefaults returns [Awards] where zero values have their respective
// default value set.
func (a Awards) WithDefaults() Awards {
	if a.Maximum == 0 {
		a.Maximum = 3
	}

	if a.Critical == 0 {
		a.Critical = 10
	}

	return a
}

// Messages optionally configures a random message to be displayed after a hit
// or a miss.
type Messages struct {
	// Hit is a random message to be displayed after a successful hit.
	Hit []string `json:"hit,omitempty"`

	// Miss is a random message to be displayed after a missed hit.
	Miss []string `json:"miss,omitempty"`
}
