package cmd

import (
	"context"
	"errors"

	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

	"github.com/bwmarrin/discordgo"
)

// Collect is the slash command requested by a user to gather snowballs to
// throw at their friends, if they don't already have some to throw or have
// requested them too quickly.
func (c *Commands) Collect(ctx context.Context, req *slash.Request) (*discordgo.InteractionResponse, error) {
	user, err := c.getUser(ctx, req)
	if err != nil {
		return nil, err
	}

	err = c.Game.Collect(user)
	if errors.Is(err, game.ErrCollectCooldown) {
		return slash.ReplyEphemeral(
			"Oh no! You need to wait another %d seconds to collect again!",
			user.GetCooldown(c.Config.Cooldown.Base, c.Config.Cooldown.Step)-int(user.LastCollected().Seconds()),
		), nil
	} else if err != nil {
		return nil, err
	}

	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return slash.ReplyEphemeral(
		"You now have %d snowballs (out of %d), throw them wisely!\n-# (next in %d seconds)",
		user.Balls, user.Capacity, user.GetCooldown(c.Config.Cooldown.Base, c.Config.Cooldown.Step),
	), nil
}
