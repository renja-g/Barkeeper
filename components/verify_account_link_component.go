package components

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/snowflake/v2"
	dbot "github.com/renja-g/Barkeeper"
	"github.com/renja-g/Barkeeper/commands"
	"github.com/renja-g/Barkeeper/constants"
	"github.com/renja-g/Barkeeper/utils"
)

func VerifyAccountLinkComponent(cfg *dbot.Config) handler.ButtonComponentHandler {
	return func(data discord.ButtonInteractionData, e *handler.ComponentEvent) error {
		dataID := e.Vars["data"]
		value, ok := commands.DataCache.Load(dataID)
		if !ok {
			return e.CreateMessage(discord.NewMessageCreateBuilder().SetContent("Verification expired. Run /link_account again.").SetEphemeral(true).Build())
		}
		if err := e.DeferUpdateMessage(); err != nil {
			return err
		}
		retry := func(message string) error {
			_, err := e.UpdateInteractionResponse(discord.NewMessageUpdateBuilder().SetContent(message).Build())
			return err
		}
		account := value.(constants.AccountData)
		summoner, err := commands.FetchSummonerData(cfg.RiotApiKey, account.PUUID, account.Region)
		if err != nil {
			return retry("Could not reach Riot. Please try again later.")
		}
		if summoner.ProfileIconId != account.VerifyImageID {
			return retry("Your profile icon doesn't match yet. Set the icon shown below and try again.")
		}
		if err := saveLinkedAccount(e.User().ID, account, summoner.ID); err != nil {
			return retry("Could not save your profile. Please try again.")
		}
		commands.DataCache.Delete(dataID)
		embed := discord.NewEmbedBuilder().
			SetTitle("Account Verified").
			SetDescription(fmt.Sprintf("Linked %s#%s (%s).", account.GameName, account.TagLine, account.Region)).
			SetColor(0x00FF00).Build()
		_, err = e.UpdateInteractionResponse(discord.NewMessageUpdateBuilder().
			SetContent("").SetEmbeds(embed).ClearContainerComponents().Build())
		return err
	}
}

func saveLinkedAccount(userID snowflake.ID, account constants.AccountData, summonerID string) error {
	return utils.UpdateProfiles(func(profiles []constants.Profile) []constants.Profile {
		index := 0
		for index < len(profiles) && profiles[index].UserID != userID {
			index++
		}
		if index == len(profiles) {
			profiles = append(profiles, constants.Profile{UserID: userID})
		}
		profile := &profiles[index]
		profile.VerifiedPUUID = &account.PUUID
		profile.RiotRegion = account.Region
		profile.SummonerID = &summonerID
		return profiles
	})
}
