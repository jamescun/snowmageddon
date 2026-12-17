package cmd

import (
	"context"
	"fmt"
	"text/template"

	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/pkg/slash"

	"github.com/bwmarrin/discordgo"
)

// hit contains the card complement template for a successful hit.
var hit = template.Must(template.New("").Parse(`**<@{{ .Source.UserID }}> threw a snowball...** :snowman:

and <@{{ .Target.UserID }}> got it right in the face! :joy: :joy: :joy:

-# +{{ .Coins }}  :coin:`))

// miss contains the card complement template for a missed throw.
var miss = template.Must(template.New("").Parse(`**<@{{ .Source.UserID }}> threw a snowball...** :snowman:

and better luck next time, <@{{ .Target.UserID }}> skillfully dodged it! :innocent:
`))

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

	targetUser := &models.User{
		GuildID:  req.Interaction.GuildID,
		UserID:   target.ID,
		UserName: target.GlobalName,

		// default values if the user doesn't exist.
		Capacity: 3,
	}

	// ensure the target user exists if not already.
	err = c.DB.CreateUser(ctx, targetUser)
	if err != nil {
		return nil, err
	}

	award := user.Throw()

	// decrements balls, increment coins on source user.
	err = c.DB.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	if award == 0 {
		return slash.ReplyCard(miss, struct {
			Source, Target *models.User
		}{user, targetUser}, 0xED5555)
	}

	// increment number of hits on target user.
	targetUser.Hit++
	err = c.DB.UpdateUser(ctx, targetUser)
	if err != nil {
		return nil, err
	}

	return slash.ReplyCard(hit, struct {
		Source, Target *models.User
		Coins          int
	}{user, targetUser, award}, 0x34E718)
}
