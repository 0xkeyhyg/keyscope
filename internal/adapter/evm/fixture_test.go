package evm

import "github.com/0xkeyhyg/keyscope/internal/adapter"

func fixture() adapter.Module {
	return adapter.Module{Name: "safe:x", Threshold: 2, Keys: []string{"a", "b", "c"}, Weights: []int{1, 1, 1}, Revoked: []string{"c"}}
}
