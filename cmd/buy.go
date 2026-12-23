package cmd

import (
	"context"
	"fmt"
	"slices"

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
		if slices.Contains(req.Message.Values, "capacity") {
			if user.Coins < c.Game.Capacity.Cost {
				return slash.ReplyEphemeral("you do not have enough coins"), nil
			} else if user.Capacity >= c.Game.Capacity.Maximum {
				return slash.ReplyEphemeral("you already have all %d upgrades", c.Game.Capacity.Maximum), nil
			}

			user.Coins -= c.Game.Capacity.Cost
			user.Capacity++
		} else if slices.Contains(req.Message.Values, "factor") {
			if user.Coins < c.Game.Factor.Cost {
				return slash.ReplyEphemeral("you do not have enough coins"), nil
			} else if user.Factor >= c.Game.Factor.Upgrades {
				return slash.ReplyEphemeral("you already have all %d upgrades", c.Game.Factor.Upgrades), nil
			}

			user.Coins -= c.Game.Factor.Cost
			user.Factor++
		} else {
			return nil, fmt.Errorf("unknown menu option")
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
										"Carry more snowballs, %d coins (%d/%d)",
										c.Game.Capacity.Cost, user.Capacity, c.Game.Capacity.Maximum,
									),
									Emoji: &discordgo.ComponentEmoji{Name: "🛍️"},
								},
								{
									Label: "Better Hit Factor",
									Value: "factor",
									Description: fmt.Sprintf(
										"Hit more targets, %d coins (%d/%d)",
										c.Game.Factor.Cost, user.Factor, c.Game.Factor.Upgrades,
									),
									Emoji: &discordgo.ComponentEmoji{Name: "📈"},
								},
							},
						},
					},
				},
			},
		},
	}, nil
}
