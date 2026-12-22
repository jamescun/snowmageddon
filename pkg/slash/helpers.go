package slash

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/bwmarrin/discordgo"
)

// Reply is a helper used to construct a formattable message reply to a
// command.
func Reply(format string, args ...any) *discordgo.InteractionResponse {
	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf(format, args...),
		},
	}
}

// ReplyEphemeral is a helper used to construct a formattable ephemeral message
// reply to a command.
func ReplyEphemeral(format string, args ...any) *discordgo.InteractionResponse {
	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf(format, args...),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
}

// ReplyCard is a helper used to render the contents of a text template as a
// card component with accent color reply to a command.
func ReplyCard(tpl *template.Template, name string, data any, accent int) (*discordgo.InteractionResponse, error) {
	var body strings.Builder
	err := tpl.ExecuteTemplate(&body, name, data)
	if err != nil {
		return nil, fmt.Errorf("could not execute card template: %w", err)
	}

	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsIsComponentsV2 | discordgo.MessageFlagsSuppressNotifications,
			Components: []discordgo.MessageComponent{
				discordgo.Container{
					AccentColor: new(accent),
					Components: []discordgo.MessageComponent{
						discordgo.TextDisplay{
							Content: body.String(),
						},
					},
				},
			},
		},
	}, nil
}
