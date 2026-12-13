package dbot

import (
	"encoding/json"

	"github.com/disgoorg/disgo/gateway"
	disgojson "github.com/disgoorg/json"
)

// Disgo 0.18 rejects the entire guild, including its initial voice states,
// if it encounters Discord channel type 20. Skip only those channel records.
func init() {
	disgojson.Unmarshal = func(data []byte, target any) error {
		if _, ok := target.(*gateway.EventGuildCreate); !ok {
			return json.Unmarshal(data, target)
		}

		var guild map[string]json.RawMessage
		if err := json.Unmarshal(data, &guild); err != nil {
			return err
		}
		var channels []json.RawMessage
		if raw, ok := guild["channels"]; ok {
			if err := json.Unmarshal(raw, &channels); err != nil {
				return err
			}
		}
		kept := channels[:0]
		for _, raw := range channels {
			var channel struct {
				Type int `json:"type"`
			}
			if err := json.Unmarshal(raw, &channel); err != nil {
				return err
			}
			if channel.Type != 20 {
				kept = append(kept, raw)
			}
		}
		if len(kept) == len(channels) {
			return json.Unmarshal(data, target)
		}
		filtered, err := json.Marshal(kept)
		if err != nil {
			return err
		}
		guild["channels"] = filtered
		payload, err := json.Marshal(guild)
		if err != nil {
			return err
		}
		return json.Unmarshal(payload, target)
	}
}
