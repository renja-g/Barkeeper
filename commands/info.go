package commands

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	dbot "github.com/renja-g/Barkeeper"
	"github.com/renja-g/Barkeeper/constants"
	"github.com/renja-g/Barkeeper/utils"
)

var info = discord.SlashCommandCreate{
	Name:        "info",
	Description: "Displays information about a given user.",
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionUser{
			Name:        "user",
			Description: "The user to get information about.",
			Required:    true,
		},
	},
}

func InfoHandler(cfg *dbot.Config) handler.SlashCommandHandler {
	return func(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		profiles, err := utils.GetProfiles()
		if err != nil {
			return err
		}

		user := data.User("user")
		userProfile := constants.Profile{}
		for _, profile := range profiles {
			if profile.UserID == user.ID {
				userProfile = profile
				break
			}
		}

		if userProfile.UserID == 0 {
			embed := discord.NewEmbedBuilder().
				SetTitle("User not found").
				SetDescriptionf("User %s not found.", user.Mention()).
				SetColor(0xff0000).
				Build()

			return e.CreateMessage(discord.MessageCreate{
				Embeds: []discord.Embed{embed},
			})
		}

		winrate := 0.0
		total := userProfile.Wins + userProfile.Losses
		if total > 0 {
			winrate = float64(userProfile.Wins) / float64(total) * 100
		}

		embedBuilder := discord.NewEmbedBuilder().
			SetTitle("User info").
			SetColor(0x3498db)

		description := fmt.Sprintf("User: %s\nRating: %d\nWins: %d\nLosses: %d\nWinrate: %.2f%%",
			user.Mention(),
			userProfile.Rating,
			userProfile.Wins,
			userProfile.Losses,
			winrate)

		embedBuilder.SetDescription(description)
		if userProfile.VerifiedPUUID == nil || *userProfile.VerifiedPUUID == "" {
			return e.CreateMessage(discord.MessageCreate{Embeds: []discord.Embed{embedBuilder.Build()}})
		}

		if err := e.DeferCreateMessage(false); err != nil {
			return err
		}
		addLeagueInfo(embedBuilder, cfg.RiotApiKey, *userProfile.VerifiedPUUID, userProfile.RiotRegion)
		_, err = e.UpdateInteractionResponse(discord.NewMessageUpdateBuilder().SetEmbeds(embedBuilder.Build()).Build())
		return err
	}
}

func addLeagueInfo(embed *discord.EmbedBuilder, apiKey, puuid, region string) {
	// Older links were verified exclusively against EUW.
	if region == "" {
		region = "EUW1"
	}
	id := url.PathEscape(puuid)
	var account constants.RiotAccountResponse
	if err := riotGet(apiKey, "europe", "/riot/account/v1/accounts/by-puuid/"+id, &account); err != nil || account.GameName == "" {
		embed.AddField("League of Legends", "Riot account details are currently unavailable.", false)
		return
	}

	name := fmt.Sprintf("%s#%s · %s", account.GameName, account.TagLine, strings.ToUpper(region))
	summoner, err := FetchSummonerData(apiKey, puuid, region)
	if err == nil && summoner.SummonerLevel > 0 {
		name += fmt.Sprintf(" · Level %d", summoner.SummonerLevel)
		embed.SetThumbnail(fmt.Sprintf("https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/v1/profile-icons/%d.jpg", summoner.ProfileIconId))
	}
	embed.AddField("League of Legends", name, false)

	var entries []constants.LeagueEntryResponse
	if err := riotGet(apiKey, region, "/lol/league/v4/entries/by-puuid/"+id, &entries); err != nil || entries == nil {
		embed.AddField("Ranked", "Ranks are currently unavailable.", false)
		return
	}
	solo, flex := "Unranked", "Unranked"
	for _, entry := range entries {
		rank := fmt.Sprintf("%s %s (%d LP)", entry.Tier, entry.Rank, entry.LeaguePoints)
		switch entry.QueueType {
		case "RANKED_SOLO_5x5":
			solo = rank
		case "RANKED_FLEX_SR":
			flex = rank
		}
	}
	embed.AddField("Solo/Duo", solo, true).AddField("Flex", flex, true)
}
