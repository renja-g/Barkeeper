package dbot

import (
	"encoding/json"
	"testing"

	"github.com/disgoorg/disgo/gateway"
)

func TestGuildCreatePreservesVoiceStates(t *testing.T) {
	const payload = `{
		"op": 0, "t": "GUILD_CREATE", "s": 2,
		"d": {
			"id": "123",
			"channels": [
				{"id": "41", "type": 0},
				{"id": "42", "type": 20},
				{"id": "43", "type": 2}
			],
			"voice_states": [{"user_id": "44", "channel_id": "43"}]
		}
	}`
	var message gateway.Message
	if err := json.Unmarshal([]byte(payload), &message); err != nil {
		t.Fatal(err)
	}
	guild := message.D.(gateway.EventGuildCreate)
	if guild.ID != 123 || len(guild.Channels) != 2 || guild.Channels[0].ID() != 41 || guild.Channels[1].ID() != 43 {
		t.Fatalf("unexpected guild or channels: %d %+v", guild.ID, guild.Channels)
	}
	if len(guild.VoiceStates) != 1 {
		t.Fatalf("expected one voice state, got %d", len(guild.VoiceStates))
	}
	state := guild.VoiceStates[0]
	if state.UserID != 44 || state.ChannelID == nil || *state.ChannelID != 43 {
		t.Fatalf("unexpected voice state: %+v", state)
	}
}
