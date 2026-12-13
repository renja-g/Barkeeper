package commands

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	dbot "github.com/renja-g/Barkeeper"
	"github.com/renja-g/Barkeeper/constants"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/google/uuid"
)

var DataCache sync.Map // verification ID to constants.AccountData

var link_account = discord.SlashCommandCreate{
	Name:        "link_account",
	Description: "Link a League of Legends account to your Discord account.",
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionString{
			Name:        "game_name",
			Description: "Your League of Legends in-game name.",
			Required:    true,
		},
		discord.ApplicationCommandOptionString{
			Name:        "tag_line",
			Description: "Your League of Legends tag line.",
			Required:    true,
		},
		discord.ApplicationCommandOptionString{
			Name:        "region",
			Description: "Your League of Legends region.",
			Required:    true,
			Choices:     getRegionChoices(),
		},
	},
}

func getRegionChoices() []discord.ApplicationCommandOptionChoiceString {
	return []discord.ApplicationCommandOptionChoiceString{
		{Name: "BR (Brazil)", Value: "BR1"},
		{Name: "EUNE (Europe Nordic & East)", Value: "EUN1"},
		{Name: "EUW (Europe West)", Value: "EUW1"},
		{Name: "JP (Japan)", Value: "JP1"},
		{Name: "KR (Korea)", Value: "KR"},
		{Name: "LAN (Latin America North)", Value: "LA1"},
		{Name: "LAS (Latin America South)", Value: "LA2"},
		{Name: "NA (North America)", Value: "NA1"},
		{Name: "OCE (Oceania)", Value: "OC1"},
		{Name: "TR (Turkey)", Value: "TR1"},
		{Name: "RU (Russia)", Value: "RU"},
		{Name: "PH (Philippines)", Value: "PH2"},
		{Name: "SG (Singapore)", Value: "SG2"},
		{Name: "TH (Thailand)", Value: "TH2"},
		{Name: "TW (Taiwan)", Value: "TW2"},
		{Name: "VN (Vietnam)", Value: "VN2"},
	}
}

func LinkAccountHandler(cfg *dbot.Config) handler.SlashCommandHandler {
	return func(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if err := e.DeferCreateMessage(true); err != nil {
			return fmt.Errorf("failed to defer message: %w", err)
		}

		gameName := data.String("game_name")
		tagLine := data.String("tag_line")
		region := data.String("region")

		lookupFailed := func() error {
			_, err := e.UpdateInteractionResponse(discord.NewMessageUpdateBuilder().
				SetContent("Could not look up that Riot account. Check the Riot ID and region or try again later.").Build())
			return err
		}
		riotResponse, err := verifyRiotAccount(cfg.RiotApiKey, gameName, tagLine)
		if err != nil || riotResponse.PUUID == "" {
			return lookupFailed()
		}

		summonerResponse, err := FetchSummonerData(cfg.RiotApiKey, riotResponse.PUUID, region)
		if err != nil {
			return lookupFailed()
		}

		accountData := constants.AccountData{
			RiotAccountResponse: *riotResponse,
			Region:              region,
			VerifyImageID:       getRandomIcon(summonerResponse.ProfileIconId),
		}

		dataID := uuid.New().String()
		DataCache.Store(dataID, accountData)

		if err := sendVerificationMessage(e, accountData, dataID); err != nil {
			DataCache.Delete(dataID)
			return err
		}
		time.AfterFunc(15*time.Minute, func() { DataCache.Delete(dataID) })
		return nil
	}
}

var icons = map[int]string{
	7:  "DEBONAIR ROSE ICON",
	9:  "DAGGERS ICON",
	10: "WINGED SWORD ICON",
	12: "FULLY STACKED MEJAI'S ICON",
	18: "MIX MIX ICON",
	21: "TREE OF LIFE ICON",
	22: "REVIVE ICON",
	23: "LIL' SPROUT ICON",
	24: "SPIKE SHIELD ICON",
	28: "TIBBERS ICON",
}

func getRandomIcon(currentIconId int) int {
	iconIDs := make([]int, 0, len(icons))
	for id := range icons {
		if id != currentIconId {
			iconIDs = append(iconIDs, id)
		}
	}
	return iconIDs[rand.Intn(len(iconIDs))]
}

func getIconName(iconID int) string {
	return icons[iconID]
}

func sendVerificationMessage(e *handler.CommandEvent, accountData constants.AccountData, dataID string) error {
	imageURL := fmt.Sprintf("https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/v1/profile-icons/%d.jpg", accountData.VerifyImageID)

	embed := discord.NewEmbedBuilder().
		SetTitle("Verify Account").
		SetDescription(fmt.Sprintf(
			"Account %s#%s has been found.\nChange your profile picture to the `%s` and click the verify button.",
			accountData.GameName, accountData.TagLine, getIconName(accountData.VerifyImageID)),
		).
		SetImage(imageURL).
		Build()

	actionRow := discord.NewPrimaryButton("Verify", "verify_acc/"+dataID)

	_, err := e.Client().Rest().UpdateInteractionResponse(
		e.ApplicationID(),
		e.Token(),
		discord.NewMessageUpdateBuilder().
			SetEmbeds(embed).
			AddActionRow(actionRow).
			Build(),
	)

	if err != nil {
		return fmt.Errorf("failed to update interaction response: %w", err)
	}

	return nil
}
