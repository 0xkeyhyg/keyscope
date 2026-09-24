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

// Sum adds the weights of all live keys in a module. Revoked keys are skipped.
func Sum(m adapter.Module) int {
	total := 0
	revoked := map[string]bool{}
	for _, r := range m.Revoked {
		revoked[r] = true
	}
	for i, k := range m.Keys {
		if revoked[k] {
			continue
		}
		if i < len(m.Weights) {
			total += m.Weights[i]
		}
	}
	return total
}

// OwnersOf returns owners or an empty slice when the module is unknown. Callers
// then report a single-key finding instead of panicking.
func OwnersOf(safe string) []string {
	owners, err := Owners(safe)
	if err != nil {
		return []string{}
	}
	return owners
}

// HasDelegate reports whether the proxy points at an implementation, which the
// auditor treats as one more authority surface.
func HasDelegate(safe string) bool {
	impl, err := callImplementationSlot(safe)
	return err == nil && impl != ""
}
