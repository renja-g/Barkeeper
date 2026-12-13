package commands

import (
	"fmt"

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

		// Check if the user has a profile
		userProfile := constants.Profile{}
		for _, profile := range profiles {
			if profile.UserID == e.SlashCommandInteractionData().User("user").ID {
				userProfile = profile
				break
			}
		}

		if userProfile.UserID == 0 {
			embed := discord.NewEmbedBuilder().
				SetTitle("User not found").
				SetDescriptionf("User %s not found.", e.SlashCommandInteractionData().User("user").Mention()).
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

		// Build basic description
		description := fmt.Sprintf("User: %s\nRating: %d\nWins: %d\nLosses: %d\nWinrate: %.2f%%",
			e.SlashCommandInteractionData().User("user").Mention(),
			userProfile.Rating,
			userProfile.Wins,
			userProfile.Losses,
			winrate)

		// If user has a linked Riot account, fetch and display additional information
		if userProfile.VerifiedPUUID != nil && *userProfile.VerifiedPUUID != "" {
			riotAccount, err := fetchRiotAccountByPUUID(cfg.RiotApiKey, *userProfile.VerifiedPUUID)
			if err == nil {
				// Try to fetch summoner data from common regions
				var summonerData *constants.SummonerResponse
				var foundRegion string
				regions := []string{"EUW1", "NA1", "KR", "EUN1", "BR1", "JP1", "LA1", "LA2", "OC1", "TR1", "RU"}
				for _, region := range regions {
					summonerData, err = fetchSummonerData(cfg.RiotApiKey, *userProfile.VerifiedPUUID, region)
					if err == nil {
						foundRegion = region
						break
					}
				}

				if summonerData != nil {
					description += fmt.Sprintf("\n\n**League of Legends Account**\nSummoner: %s#%s\nLevel: %d",
						riotAccount.GameName,
						riotAccount.TagLine,
						summonerData.SummonerLevel)

					// Fetch ranked information
					soloRank := "Unranked"
					flexRank := "Unranked"

					rankedData, err := fetchRankedData(cfg.RiotApiKey, summonerData.ID, foundRegion)
					if err == nil && rankedData != nil {
						for _, entry := range rankedData {
							rankStr := fmt.Sprintf("%s %s (%d LP)", entry.Tier, entry.Rank, entry.LeaguePoints)
							if entry.QueueType == "RANKED_SOLO_5x5" {
								soloRank = rankStr
							} else if entry.QueueType == "RANKED_FLEX_SR" {
								flexRank = rankStr
							}
						}
					}

					description += fmt.Sprintf("\nSolo/Duo: %s\nFlex: %s", soloRank, flexRank)

					// Set profile icon as thumbnail
					iconURL := fmt.Sprintf("https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/v1/profile-icons/%d.jpg",
						summonerData.ProfileIconId)
					embedBuilder.SetThumbnail(iconURL)
				} else {
					description += fmt.Sprintf("\n\n**League of Legends Account**\nSummoner: %s#%s",
						riotAccount.GameName,
						riotAccount.TagLine)
				}
			}
		}

		embedBuilder.SetDescription(description)

		return e.CreateMessage(discord.MessageCreate{
			Embeds: []discord.Embed{embedBuilder.Build()},
		})
	}
}

// fetchRiotAccountByPUUID fetches the Riot account information using a PUUID
func fetchRiotAccountByPUUID(apiKey, puuid string) (*constants.RiotAccountResponse, error) {
	url := fmt.Sprintf("https://europe.api.riotgames.com/riot/account/v1/accounts/by-puuid/%s?api_key=%s", puuid, apiKey)
	return makeRequest[constants.RiotAccountResponse](url, "Failed to fetch Riot account")
}

// fetchRankedData fetches the ranked league entries for a summoner
func fetchRankedData(apiKey, summonerID, region string) ([]constants.LeagueEntryResponse, error) {
	url := fmt.Sprintf("https://%s.api.riotgames.com/lol/league/v4/entries/by-summoner/%s?api_key=%s", region, summonerID, apiKey)
	result, err := makeRequest[[]constants.LeagueEntryResponse](url, "Failed to fetch ranked data")
	if err != nil {
		return nil, err
	}
	return *result, nil
}
