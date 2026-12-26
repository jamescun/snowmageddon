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

	res, err := c.Game.Collect(user)
	if errors.Is(err, game.ErrCollectCooldown) {
		if res.Balls != 0 {
			return slash.ReplyEphemeral(
				"You still have %d %s to throw!\n-# (next in %.0f seconds)",
				res.Balls, c.Theme.Item.Count(res.Balls, "snowballs"), res.Remaining.Seconds(),
			), nil
		}

		return slash.ReplyEphemeral(
			"Oh no! You need to wait another %.0f seconds to collect again!",
			res.Remaining.Seconds(),
		), nil
	} else if err != nil {
		return nil, err
	}

	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return slash.ReplyEphemeral(
		"You now have %d %s (out of %d), throw them wisely!\n-# (next in %.0f seconds)",
		user.Balls, c.Theme.Item.Count(res.Balls, "snowballs"), user.Capacity, res.Remaining.Seconds(),
	), nil
}
