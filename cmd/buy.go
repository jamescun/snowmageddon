package cmd

import (
	"context"
	"errors"
	"fmt"

	"go.jamescun.com/snowmageddon/game"
	"go.jamescun.com/snowmageddon/pkg/slash"

	"github.com/bwmarrin/discordgo"
)

// Buy is the slash command requested by a user for their own or someone
// elses current profile of snowball activities.
func (c *Commands) Buy(ctx context.Context, req *slash.Request) (*discordgo.InteractionResponse, error) {
	user, err := c.getUser(ctx, req)
	if err != nil {
		return nil, err
	}

	if req.Message != nil {
		// handle reply to the message.

		if len(req.Message.Values) != 1 {
			return nil, fmt.Errorf("expected 1 message value, got %d", len(req.Message.Values))
		}

		upgrade := game.NewUpgrade(req.Message.Values[0])

		err := c.Game.Buy(user, upgrade)
		if errors.Is(err, game.ErrNoUpgrades) {
			return slash.ReplyEphemeral("you already have all %s upgrades.", upgrade), nil
		} else if errors.Is(err, game.ErrNotEnoughCoins) {
			return slash.ReplyEphemeral("you do not have enough coins for %s upgrade.", upgrade), nil
		} else if err != nil {
			return nil, err
		}

		err = c.DB.UpdateUser(ctx, user)
		if err != nil {
			return nil, err
		}

		return slash.ReplyEphemeral("you have upgraded!"), nil
	}

	// TODO(jc): only display upgrades that are still available to the user,
	// and have not been maxed out.

	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			CustomID: "buy",
			Content:  fmt.Sprintf("What would you like to buy?\n\nBalance: %d :coin:\n", user.Coins),
			Flags:    discordgo.MessageFlagsEphemeral,
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.SelectMenu{
							MenuType:    discordgo.StringSelectMenu,
							CustomID:    "buy",
							Placeholder: "Select Upgrade",
							Options: []discordgo.SelectMenuOption{
								{
									Label: "More Capacity",
									Value: "capacity",
									Description: fmt.Sprintf(
										"Carry more %s, %d coins (%d/%d)", c.Theme.Item.Get("snowballs"),
										c.Config.Capacity.GetCost(),
										c.Config.Capacity.GetBase()+user.Capacity, c.Config.Capacity.GetUpgrades(),
									),
									Emoji: &discordgo.ComponentEmoji{Name: "🛍️"},
								},
								{
									Label: "Better Hit Factor",
									Value: "factor",
									Description: fmt.Sprintf(
										"Hit more targets, %d coins (%d/%d)",
										c.Config.Factor.GetCost(), user.Factor, c.Config.Factor.GetUpgrades(),
									),
									Emoji: &discordgo.ComponentEmoji{Name: "📈"},
								},
								{
									Label: fmt.Sprintf("Decreased Cooldown (%.0f seconds)", c.Config.Cooldown.GetStep().Seconds()),
									Value: "cooldown",
									Description: fmt.Sprintf(
										"Less time between collections, %d coins, (%d/%d)",
										c.Config.Cooldown.GetCost(), user.Cooldown, c.Config.Cooldown.GetUpgrades(),
									),
									Emoji: &discordgo.ComponentEmoji{Name: "⏱️"},
								},
								{
									Label: "More Modifiers",
									Value: "modifier",
									Description: fmt.Sprintf(
										"More throw adjectives, %d coins, (%d/%d)",
										c.Config.Modifier.GetCost(), user.Modifier, c.Config.Modifier.GetUpgrades(),
									),
									Emoji: &discordgo.ComponentEmoji{Name: "⚔️"},
								},
							},
						},
					},
				},
			},
		},
	}, nil
}
