package solana

import (
	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

type Solana struct{}

func (Solana) Name() string { return "solana" }

func init() { adapter.Register(Solana{}) }

func (Solana) Modules(account string) ([]adapter.Module, error) {
	st, err := FetchMultisig(account)
	if err != nil {
		return nil, err
	}
	return Parse(st), nil
}

// Parse builds one module from an on-chain multisig account state.
func Parse(st State) []adapter.Module {
	m := adapter.Module{Name: "solana-multisig", Threshold: st.Threshold}
	for i, k := range st.Signers {
		m.Keys = append(m.Keys, k)
		if i < len(st.Weights) {
			m.Weights = append(m.Weights, st.Weights[i])
		}
	}
	m.Revoked = st.Revoked
	return []adapter.Module{m}
}

// State is the on-chain multisig layout, trimmed to the fields we audit.
type State struct {
	Threshold int
	Signers   []string
	Weights   []int
	Revoked   []string
}

// FetchMultisig is a stub until the RPC decoder lands.
func FetchMultisig(addr string) (State, error) { return State{Threshold: 1, Signers: []string{addr}}, nil }
