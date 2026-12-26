// Package cmd contains the individual slash command handlers for the bot.
package cmd

import (
	"context"
	"fmt"
	"strings"
	"text/template"

	"go.jamescun.com/snowmageddon/db"
	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"

	"github.com/bwmarrin/discordgo"
)

// Commands contains the configuration given to each slash command registered
// with the Discord API.
type Commands struct {
	DB db.DB

	// Config contains the gameplay configuration.
	Config configv1.Game

	// Theme contains the text for the configured game theme.
	Theme configv1.Theme

	// Game is the game engine logic for Snowmageddon.
	Game *game.Engine

	// Cards are the markdown-formatted templates used to generate the cards
	// displayed to the user for the leaderboard, profile and after a hit/miss.
	Cards *template.Template
}

// ParseCards parses a string containing the markdown-formatted templates used
// to generate the card displayed to the user for the leaderboard, profile and
// after a hit/miss.
func ParseCards(cards string) (*template.Template, error) {
	return template.New("").Funcs(template.FuncMap{
		"add":   add,
		"lower": strings.ToLower,
		"title": strings.Title,
		"trim":  strings.TrimSpace,
		"upper": strings.ToUpper,
	}).Parse(cards)
}

// Register the slash commands with the Discord API.
func (c *Commands) Register(srv *slash.Server) {
	srv.Register(&discordgo.ApplicationCommand{
		Name:        "buy",
		Description: "khajit has upgrades if you have coin",
	}, c.Buy)

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "collect",
		Description: fmt.Sprintf("collect %s to throw at your friends", c.Theme.Item.Get("snowballs")),
	}, c.Collect)

	if c.Config.FreeThrow {
		srv.Register(&discordgo.ApplicationCommand{
			Name:        "throw",
			Description: fmt.Sprintf("throw one of your %s at a friend", c.Theme.Item.Get("snowballs")),
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionUser,
					Name:        "target",
					Description: fmt.Sprintf("who to throw the %s at", c.Theme.Item.Count(1, "snowball")),
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "item",
					Description: "what would you like to throw?",
					Required:    true,
				},
			},
		}, c.Throw)
	} else {
		srv.Register(&discordgo.ApplicationCommand{
			Name:        "throw",
			Description: fmt.Sprintf("throw one of your %s at a friend", c.Theme.Item.Get("snowballs")),
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionUser,
					Name:        "target",
					Description: fmt.Sprintf("who to throw the %s at", c.Theme.Item.Count(1, "snowball")),
					Required:    true,
				},
			},
		}, c.Throw)
	}

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "profile",
		Description: fmt.Sprintf("get your or somebody elses %s shenanigans", c.Theme.Item.Count(1, "snowball")),
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "target",
				Description: "profile to get if not your own",
			},
		},
	}, c.Profile)

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "leaderboard",
		Description: "see the most hit and most successful throwers",
	}, c.Leaderboard)
}

func (c *Commands) getUser(ctx context.Context, req *slash.Request) (*models.User, error) {
	user := &models.User{
		GuildID:  req.Interaction.GuildID,
		UserID:   req.User.ID,
		UserName: req.User.GlobalName,
	}

	// will update the user model if they already exist.
	err := c.DB.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// add returns the combines value of a and b.
func add(a, b int) int {
	return a + b
}
