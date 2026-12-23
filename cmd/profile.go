package cmd

import (
	"context"
	"fmt"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"
	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/pkg/slash"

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

		targetUser := &models.User{
			GuildID:  req.Interaction.GuildID,
			UserID:   target.ID,
			UserName: target.GlobalName,

			// default values if the user doesn't exist.
			Capacity: c.Game.Capacity.Base,
		}

		// ensure the target user exists if not already.
		err = c.DB.CreateUser(ctx, targetUser)
		if err != nil {
			return nil, err
		}

		user = targetUser
	}

	return slash.ReplyCard(cards, "profile", struct {
		Game configv1.Game
		User *models.User
	}{c.Game, user}, 0x7289da)
}
