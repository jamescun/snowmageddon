package cmd

import (
	"context"
	"time"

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

	if next := user.NextCollect(time.Duration(c.Game.Cooldown) * time.Second); next > 0 {
		if user.Balls != 0 {
			// ignore cooldown warning if the user still has snowballs.
			return slash.ReplyEphemeral("You still have %d balls left to throw.", user.Balls), nil
		}

		return slash.ReplyEphemeral(
			"Oh no! You need to wait another %.0f seconds to collect again!",
			next.Seconds(),
		), nil
	}

	user.Collect()

	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return slash.ReplyEphemeral(
		"You now have %d snowballs (out of %d), throw them wisely!",
		user.Balls, user.Capacity,
	), nil
}
