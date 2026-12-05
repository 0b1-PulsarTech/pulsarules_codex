package list

import (
	"encoding/json"
	"fmt"
	"io"
)

type analyzerJSON struct {
	ID        string      `json:"id"`
	Group     string      `json:"group"`
	Scope     string      `json:"scope"`
	Rule      string      `json:"rule"`
	Severity  string      `json:"severity"`
	Summary   string      `json:"summary"`
	Languages []string    `json:"languages"`
	Internal  bool        `json:"internal"`
	Params    []paramJSON `json:"params"`
}

type paramJSON struct {
	Name    string            `json:"name"`
	Kind    string            `json:"kind"`
	Default string            `json:"default"`
	Doc     string            `json:"doc"`
	PerPath bool              `json:"per_path"`
	Presets map[string]string `json:"presets"`
}

func renderJSON(writer io.Writer, payload any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return fmt.Errorf("encode analyzers: %w", err)
	}
	return nil
}
