package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/renja-g/Barkeeper/constants"
)

var riotClient = &http.Client{
	Timeout:       4 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func riotGet(apiKey, region, path string, result any) error {
	if apiKey == "" {
		return fmt.Errorf("Riot API key is missing")
	}
	host := strings.ToLower(region) + ".api.riotgames.com"
	req, err := http.NewRequest(http.MethodGet, "https://"+host+path, nil)
	if err != nil {
		return err
	}
	if req.Host != host {
		return fmt.Errorf("invalid Riot region")
	}
	req.Header.Set("X-Riot-Token", apiKey)
	resp, err := riotClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Riot returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

func verifyRiotAccount(apiKey, gameName, tagLine string) (*constants.RiotAccountResponse, error) {
	var account constants.RiotAccountResponse
	path := "/riot/account/v1/accounts/by-riot-id/" + url.PathEscape(gameName) + "/" + url.PathEscape(tagLine)
	err := riotGet(apiKey, "europe", path, &account)
	return &account, err
}

func FetchSummonerData(apiKey, puuid, region string) (*constants.SummonerResponse, error) {
	var summoner constants.SummonerResponse
	err := riotGet(apiKey, region, "/lol/summoner/v4/summoners/by-puuid/"+url.PathEscape(puuid), &summoner)
	return &summoner, err
}
