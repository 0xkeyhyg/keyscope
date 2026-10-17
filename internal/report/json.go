package report

import (
	"encoding/json"
	"io"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

// JSON writes the machine-readable report.
func JSON(w io.Writer, mods []adapter.Module) error {
	return json.NewEncoder(w).Encode(mods)
}
