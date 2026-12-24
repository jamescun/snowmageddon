// Package cmd contains the individual slash command handlers for the bot.
package cmd

import (
	"context"
	"embed"
	"text/template"

	"go.jamescun.com/snowmageddon/db"
	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"

	"github.com/bwmarrin/discordgo"
)

var (
	//go:embed cards
	raw   embed.FS
	cards = template.Must(template.New("").ParseFS(raw, "cards/*"))
)

// Commands contains the configuration given to each slash command registered
// with the Discord API.
type Commands struct {
	DB db.DB

	// Config contains the gameplay configuration.
	Config configv1.Game

	// Game is the game engine logic for Snowmageddon.
	Game *game.Engine
}

// Register the slash commands with the Discord API.
func (c *Commands) Register(srv *slash.Server) {
	srv.Register(&discordgo.ApplicationCommand{
		Name:        "buy",
		Description: "khajit has upgrades if you have coin",
	}, c.Buy)

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "collect",
		Description: "collect snowballs to throw at your friends",
	}, c.Collect)

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "throw",
		Description: "throw one of your snowballs at a friend",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "target",
				Description: "who to throw the snowball at",
				Required:    true,
			},
		},
	}, c.Throw)

	srv.Register(&discordgo.ApplicationCommand{
		Name:        "profile",
		Description: "get your or somebody elses snowball shenanigans",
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
	user := c.Game.UserDefaults(&models.User{
		GuildID:  req.Interaction.GuildID,
		UserID:   req.User.ID,
		UserName: req.User.GlobalName,
	})

	// will update the user model if they already exist.
	err := c.DB.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
