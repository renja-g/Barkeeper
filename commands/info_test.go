package commands

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

type riotTransport func(*http.Request) (*http.Response, error)

func (f riotTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLeagueInfo(t *testing.T) {
	for _, test := range []struct {
		name, region, platform, entries, solo, flex string
		status                                      int
	}{
		{"ranked", "NA1", "na1", `[{"queueType":"RANKED_FLEX_SR","tier":"GOLD","rank":"III","leaguePoints":21},{"queueType":"RANKED_SOLO_5x5","tier":"PLATINUM","rank":"I","leaguePoints":63}]`, "PLATINUM I (63 LP)", "GOLD III (21 LP)", 200},
		{"legacy account", "", "euw1", "[]", "Unranked", "Unranked", 200},
		{"rate limited", "KR", "kr", "", "Ranks are currently unavailable.", "", 429},
	} {
		t.Run(test.name, func(t *testing.T) {
			old := riotClient.Transport
			t.Cleanup(func() { riotClient.Transport = old })
			riotClient.Transport = riotTransport(func(req *http.Request) (*http.Response, error) {
				if req.Header.Get("X-Riot-Token") != "test-key" || req.URL.RawQuery != "" {
					t.Fatal("expected credentials only in the Riot header")
				}
				status := 200
				var body string
				switch req.URL.Host + req.URL.Path {
				case "europe.api.riotgames.com/riot/account/v1/accounts/by-puuid/player":
					body = `{"gameName":"Player","tagLine":"123"}`
				case test.platform + ".api.riotgames.com/lol/summoner/v4/summoners/by-puuid/player":
					body = `{"profileIconId":12,"summonerLevel":42}`
				case test.platform + ".api.riotgames.com/lol/league/v4/entries/by-puuid/player":
					body, status = test.entries, test.status
				default:
					t.Fatalf("unexpected URL %s", req.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			builder := discord.NewEmbedBuilder().SetDescription("Rating: 7")
			addLeagueInfo(builder, "test-key", "player", test.region)
			embed := builder.Build()
			if embed.Description != "Rating: 7" || embed.Thumbnail == nil || len(embed.Fields) < 2 || !strings.Contains(embed.Fields[0].Value, "Player#123") || !strings.Contains(embed.Fields[0].Value, "Level 42") {
				t.Fatalf("missing profile information: %+v", embed)
			}
			if embed.Fields[1].Value != test.solo || (test.flex != "" && (len(embed.Fields) != 3 || embed.Fields[2].Value != test.flex)) {
				t.Fatalf("unexpected ranks: %+v", embed.Fields)
			}
		})
	}
}
