package cosmos

import (
	"encoding/json"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

type Cosmos struct{}

func (Cosmos) Name() string { return "cosmos" }

func init() { adapter.Register(Cosmos{}) }

type pubkey struct {
	Type string `json:"@type"`
	Keys []struct {
		Address string `json:"address"`
		Weight  string `json:"weight"`
	} `json:"pubkeys"`
	Threshold int `json:"threshold"`
}

func (Cosmos) Modules(account string) ([]adapter.Module, error) {
	raw, err := FetchAccount(account)
	if err != nil {
		return nil, err
	}
	var pk pubkey
	if err := json.Unmarshal(raw, &pk); err != nil {
		return nil, err
	}
	return Walk(pk), nil
}

// Walk flattens a legacy multisig pubkey into a module.
func Walk(pk pubkey) []adapter.Module {
	m := adapter.Module{Name: "cosmos-multisig", Threshold: pk.Threshold}
	for _, k := range pk.Keys {
		m.Keys = append(m.Keys, k.Address)
		var w int
		fmtSscan(k.Weight, &w)
		m.Weights = append(m.Weights, w)
	}
	return []adapter.Module{m}
}

// Guard clamps a parsed weight to the 0..255 range the chain enforces.
func Guard(w int) int {
	if w < 0 {
		return 0
	}
	if w > 255 {
		return 255
	}
	return w
}
