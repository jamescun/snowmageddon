package cmd

import (
	"context"
	"fmt"

	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/pkg/slash"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"

	"github.com/bwmarrin/discordgo"
)

// Profile is the slash command requested by a user for their own or someone
// elses current profile of snowball activities.
func (c *Commands) Profile(ctx context.Context, req *slash.Request) (*discordgo.InteractionResponse, error) {
	user, err := c.getUser(ctx, req)
	if err != nil {
		return nil, err
	}

	opt := req.Command.GetOption("target")
	if opt != nil {
		target := opt.UserValue(req.Session)
		if target == nil {
			return nil, fmt.Errorf("target option did not contain user")
		}

		targetUser := c.Game.UserDefaults(&models.User{
			GuildID:  req.Interaction.GuildID,
			UserID:   target.ID,
			UserName: target.GlobalName,
		})

		// ensure the target user exists if not already.
		err = c.DB.CreateUser(ctx, targetUser)
		if err != nil {
			return nil, err
		}

		user = targetUser
	}

	return slash.ReplyCard(c.Cards, "profile", struct {
		Config configv1.Game
		Theme  configv1.Theme
		User   *models.User
	}{c.Config, c.Theme, user}, 0x7289da)
}
