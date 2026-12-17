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

	// Cooldown configures the duration between user attempts to collect more
	// snowballs, in seconds.
	Cooldown int `json:"cooldown"`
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
