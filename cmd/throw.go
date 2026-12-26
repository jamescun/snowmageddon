package cmd

import (
	"context"
	"errors"
	"fmt"

	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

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
		return slash.Reply("Tough luck! You don't have any %s to throw!", c.Theme.Item.Get("snowballs")), nil
	}

	opt := req.Command.GetOption("target")
	if opt == nil {
		return slash.ReplyEphemeral("usage: /throw @user"), nil
	}

	target := opt.UserValue(req.Session)
	if target == nil {
		return nil, fmt.Errorf("target option did not contain user")
	}

	// users cannot throw snowballs at themselves.
	if user.UserID == target.ID {
		return slash.ReplyEphemeral("Why would you throw a %s at yourself?", c.Theme.Item.Count(1, "snowball")), nil
	}

	targetUser := &models.User{
		GuildID:  req.Interaction.GuildID,
		UserID:   target.ID,
		UserName: target.GlobalName,
	}

	// ensure the target user exists if not already.
	err = c.DB.CreateUser(ctx, targetUser)
	if err != nil {
		return nil, err
	}

	// name of item being thrown when free throw is enabled.
	item := ""

	if c.Config.FreeThrow {
		opt := req.Command.GetOption("item")
		if opt == nil {
			return slash.ReplyEphemeral("usage: /throw @user <item>"), nil
		}

		item = opt.StringValue()
		if item == "" {
			return slash.ReplyEphemeral("usage: /throw @user <item>"), nil
		} else if len(item) > 32 {
			return slash.ReplyEphemeral("item cannot exceed 32 characters"), nil
		}
	}

	result, err := c.Game.Throw(user, targetUser, item)
	if errors.Is(err, game.ErrNotEnoughBalls) {
		return slash.Reply("Tough luck! You don't have any %s to throw!", c.Theme.Item.Get("snowballs")), nil
	} else if err != nil {
		return nil, err
	}

	// update source user statistics after throw.
	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	if !result.Hit {
		return slash.ReplyCard(c.Cards, "throw", result, 0xED5555)
	}

	// update target user statistics after throw.
	err = c.DB.UpdateUser(ctx, targetUser)
	if err != nil {
		return nil, err
	}

	return slash.ReplyCard(c.Cards, "throw", result, 0x34E718)
}
