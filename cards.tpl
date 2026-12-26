{{ define "leaderboard" }}### Most Hit :joy:

{{ range .Hit -}}
<@{{ .UserID }}> - **{{ .Hit }}**
{{ end }}
### Most Successful Throws :muscle:

{{ range .Hits -}}
<@{{ .UserID }}> - **{{ .Hits }}**
{{ end }}
{{ end }}

{{ define "profile" }}## Server Leaderboard

### Profile for <@{{ .User.UserID }}>:

{{ .Theme.Item.Get "snowballs" | title }}/Capacity: **{{ .User.Balls }}/{{ add .Config.Capacity.GetBase .User.Capacity }}**
Hit Factor: **{{ .User.Factor }}/{{ .Config.Factor.GetUpgrades }}**
Kill/Death: **{{ .User.Hits }}/{{ .User.Hit }}** ({{ printf "%.2f" .User.KDR }}%)
Hits/Misses: **{{ .User.Hits }}/{{ .User.Misses }}** ({{ printf "%.2f" .User.HitRate }}%)
Cooldown: **{{ .User.GetCooldown .Config.Cooldown.Base .Config.Cooldown.Step }}s**

**Coins: {{ .User.Coins }}** :coin:
{{ end }}

{{ define "throw" }}**<@{{ .Source.UserID }}> {{ .Modifier }} a {{ .Item.Count 1 "snowball" }}...** <a:snowball_fight:1583216317794750575>

and <@{{ .Target.UserID }}> {{ .Message }}

{{ if .Hit -}}
{{ if .Critical }}**CRITICAL HIT**
{{ end -}}
-# **+{{ .Coins }}** :coin: ({{ .Source.Balls }} {{ .Item.Count .Source.Balls "snowballs" }} remaining)
{{ else -}}
-# ({{ .Source.Balls }} {{ .Item.Count .Source.Balls "snowballs" }} remaining)
{{ end -}}
{{ end }}
