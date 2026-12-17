package cmd

import (
	"context"
	"text/template"

	"go.jamescun.com/snowmageddon/db/models"
	"go.jamescun.com/snowmageddon/pkg/slash"

	"github.com/bwmarrin/discordgo"
)

// leaderboard contains the card component template for the leaderboard.
var leaderboard = template.Must(template.New("").Parse(`**Most Hit** :joy:
{{ range .Hit }}
<@{{ .UserID }}> - **{{ .Hit }}**
{{ end }}
**Most Successful Throws** :muscle:
{{ range .Hits }}
<@{{ .UserID }}> - **{{ .Hits }}**
{{ end }}
`))

// Leaderboard is the slash command requested by the user to display the top 5
// hit and hitters in the guild.
func (c *Commands) Leaderboard(ctx context.Context, req *slash.Request) (*discordgo.InteractionResponse, error) {
	hit, err := c.DB.ListMostHit(ctx, req.Interaction.GuildID, 5)
	if err != nil {
		return nil, err
	}

	hits, err := c.DB.ListMostHits(ctx, req.Interaction.GuildID, 5)
	if err != nil {
		return nil, err
	}

	return slash.ReplyCard(leaderboard, struct {
		Hit  []models.User
		Hits []models.User
	}{hit, hits}, 0x7289da)
}
