package components

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/renja-g/Barkeeper/constants"
)

func TestRelinkPreservesProfile(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(dir); err != nil {
			t.Error(err)
		}
	})
	if err := os.Mkdir("data", 0700); err != nil {
		t.Fatal(err)
	}
	const path = "data/profiles.json"
	if err := os.WriteFile(path, []byte(`[{"userID":"1","wins":5,"rating":8}]`), 0600); err != nil {
		t.Fatal(err)
	}
	account := constants.AccountData{Region: "EUW1"}
	account.PUUID = "old-player"
	if err := saveLinkedAccount(1, account, "old-summoner"); err != nil {
		t.Fatal(err)
	}
	account.Region, account.PUUID = "KR", "new"
	if err := saveLinkedAccount(1, account, ""); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var profiles []constants.Profile
	if err := json.Unmarshal(raw, &profiles); err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Wins != 5 || profiles[0].Rating != 8 || profiles[0].RiotRegion != "KR" || profiles[0].VerifiedPUUID == nil || *profiles[0].VerifiedPUUID != "new" {
		t.Fatalf("unexpected profile after relinking: %+v", profiles)
	}
}
