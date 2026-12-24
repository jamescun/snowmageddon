package cmd

import (
	"context"
	"fmt"

	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/pkg/slash"

	configv1 "go.jamescun.com/snowmageddon/api/v1/config"

	"github.com/bwmarrin/discordgo"
)

// Throw is the slash command requested by a user to throw one of their
// snowballs at another user, if they have some to throw.
func (c *Commands) Throw(ctx context.Context, req *slash.Request) (*discordgo.InteractionResponse, error) {
	user, err := c.getUser(ctx, req)
	if err != nil {
		return nil, err
	}

	if user.Balls == 0 {
		return slash.Reply("Tough luck! You don't have any snowballs to throw!"), nil
	}

	opt := req.Command.GetOption("target")
	if opt == nil {
		return nil, fmt.Errorf("command did not contain target option")
	}

	target := opt.UserValue(req.Session)
	if target == nil {
		return nil, fmt.Errorf("target option did not contain user")
	}

	// users cannot throw snowballs at themselves.
	if user.UserID == target.ID {
		return slash.ReplyEphemeral("Why would you throw a snowball at yourself?"), nil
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

	// NOTE(jc): should probably move the throw logic out of the db model.
	award := user.Throw(
		c.Game.Factor.Lower,
		c.Game.Factor.Upper,
		c.Game.Factor.Upgrades,
		c.Game.Crits,
	)

	// decrements balls, increment coins on source user.
	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	if award == 0 {
		return slash.ReplyCard(cards, "miss", struct {
			Game           configv1.Game
			Source, Target *models.User
		}{c.Game, user, targetUser}, 0xED5555)
	}

	// increment number of hits on target user.
	targetUser.Hit++
	err = c.DB.UpdateUser(ctx, targetUser)
	if err != nil {
		return nil, err
	}

	return slash.ReplyCard(cards, "hit", struct {
		Game           configv1.Game
		Source, Target *models.User
		Coins          int
	}{c.Game, user, targetUser, award}, 0x34E718)
}
