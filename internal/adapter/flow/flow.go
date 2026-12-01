package flow

import (
	"encoding/json"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

type Flow struct{}

func (Flow) Name() string { return "flow" }

func init() { adapter.Register(Flow{}) }

type account struct {
	Keys []struct {
		Index     int    `json:"index"`
		PublicKey string `json:"public_key"`
		Weight    int    `json:"weight"`
		Revoked   bool   `json:"revoked"`
	} `json:"keys"`
	Contracts map[string]string `json:"contracts"`
}

func (Flow) Modules(accountAddr string) ([]adapter.Module, error) {
	raw, err := FetchAccount(accountAddr)
	if err != nil {
		return nil, err
	}
	var acct account
	if err := json.Unmarshal(raw, &acct); err != nil {
		return nil, err
	}
	return Parse(acct), nil
}

// Parse turns an account key list into modules grouped by weight.
func Parse(acct account) []adapter.Module {
	m := adapter.Module{Name: "flow-account"}
	for _, k := range acct.Keys {
		if k.Revoked {
			m.Revoked = append(m.Revoked, k.PublicKey)
			continue
		}
		m.Keys = append(m.Keys, k.PublicKey)
		m.Weights = append(m.Weights, k.Weight)
	}
	return []adapter.Module{m}
}

// FetchAccount is a stub until the REST endpoint is wired.
func FetchAccount(addr string) ([]byte, error) { return nil, errNotWired }

var errNotWired = errStr("flow: endpoint not wired")

type errStr string
func (e errStr) Error() string { return string(e) }

// Endpoint is the access node REST base, overridable for tests.
var Endpoint = "https://rest-mainnet.onflow.org"

// FetchAccount GETs /v1/accounts/{addr}.
func (Flow) fetch(addr string) ([]byte, error) {
	return httpGetJSON(Endpoint + "/v1/accounts/" + addr + "?expand=keys")
}

// Index maps the key index to its weight so revoked entries keep their slot.
func Index(acct account) map[int]int {
	out := map[int]int{}
	for _, k := range acct.Keys {
		out[k.Index] = k.Weight
	}
	return out
}

// WeightSum adds live key weights, skipping revoked entries.
func WeightSum(acct account) int {
	sum := 0
	for _, k := range acct.Keys {
		if !k.Revoked {
			sum += k.Weight
		}
	}
	return sum
}

// RevokedFlag reports whether the key entry carries the revoked bit.
func RevokedFlag(k struct {
	Index     int    `json:"index"`
	PublicKey string `json:"public_key"`
	Weight    int    `json:"weight"`
	Revoked   bool   `json:"revoked"`
}) bool {
	return k.Revoked
}

// WeightTable renders per-key weights for the report.
func WeightTable(acct account) map[int]int {
	out := map[int]int{}
	for _, k := range acct.Keys {
		out[k.Index] = k.Weight
	}
	return out
}

// Threshold returns the minimum weight the account requires.
func Threshold(contracts map[string]string) int {
	if _, ok := contracts["FlowThreshold"]; ok {
		return 1000
	}
	return 1
}

// CheckRevoked reports revoked keys that still carry weight, a common rotation bug.
func CheckRevoked(acct account) []string {
	var out []string
	for _, k := range acct.Keys {
		if k.Revoked && k.Weight > 0 {
			out = append(out, k.PublicKey)
		}
	}
	return out
}
