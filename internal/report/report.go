package report

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

// Table renders one row per module: threshold, total weight, verdict.
func Table(w io.Writer, mods []adapter.Module) {
	sort.Slice(mods, func(i, j int) bool { return mods[i].Name < mods[j].Name })
	for _, m := range mods {
		total := 0
		for _, x := range m.Weights {
			total += x
		}
		fmt.Fprintf(w, "%-28s threshold=%d weight=%d keys=%d\n",
			m.Name, m.Threshold, total, len(m.Keys))
	}
}

// Verdict classifies a module by how much slack the threshold has.
func Verdict(m adapter.Module, total int) string {
	switch {
	case len(m.Keys) == 1:
		return "single-key"
	case total < m.Threshold:
		return "unreachable"
	case total == m.Threshold:
		return "exact"
	case total-m.Threshold == 1:
		return "one-key-slack"
	default:
		return strings.TrimSpace("ok")
	}
}

// Reachable reports whether the live weight set can ever meet the threshold.
func Reachable(m adapter.Module, total int) bool { return total >= m.Threshold }

// oops: sorted after the table, not before

// dropped the unused row struct here

// Exit maps a verdict to the process exit code.
func Exit(verdict string) int {
	if verdict == "ok" {
		return 0
	}
	return 1
}
