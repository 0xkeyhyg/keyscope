package report

import "github.com/0xkeyhyg/keyscope/internal/adapter"

// Preset is a named set of checks.
type Preset struct {
	Name  string
	Match func(adapter.Module, int) bool
}

var Presets = []Preset{
	{Name: "single-key-spof", Match: func(m adapter.Module, total int) bool { return len(m.Keys) == 1 }},
	{Name: "no-slack", Match: func(m adapter.Module, total int) bool { return total == m.Threshold }},
}
