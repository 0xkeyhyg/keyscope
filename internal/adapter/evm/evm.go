package evm

import (
	"fmt"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

type EVM struct{}

func (EVM) Name() string { return "evm" }

func init() { adapter.Register(EVM{}) }

func (EVM) Modules(account string) ([]adapter.Module, error) {
	// owners are read from the Safe singleton's getOwners(), threshold from getThreshold()
	owners, err := Owners(account)
	if err != nil {
		return nil, err
	}
	mods := make([]adapter.Module, 0, len(owners))
	for _, o := range owners {
		mods = append(mods, adapter.Module{Name: "safe:" + account, Keys: []string{o}})
	}
	if len(mods) == 0 {
		return nil, fmt.Errorf("no owners for %s", account)
	}
	return mods, nil
}

// Owners reads the owner set. Read-only, single eth_call batch.
func Owners(safe string) ([]string, error) {
	return callGetOwners(safe)
}
