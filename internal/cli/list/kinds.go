package list

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const (
	formatText = "text"
	formatJSON = "json"
)

type Sources struct {
	Catalog     func() []registry.Listing
	Presets     func() []string
	Formats     func() []string
	PresetParam func(preset, analyzerID, param string) (value any, found bool)
}

type request struct {
	idx      *knowledge.Index
	src      Sources
	kind     string
	operands []string
	format   string

	unenforced bool
}

type kind struct {
	name    string
	operand string
	formats []string
	write   func(out io.Writer, req request) error
}

func kinds() []kind {
	textOnly := []string{formatText}
	return []kind{
		{"skills", "", textOnly, writeSkills},
		{"rules", "", []string{formatText, formatJSON}, writeRules},
		{"patterns", "", textOnly, writePatterns},
		{"workflows", "", textOnly, writeWorkflows},
		{"subagents", "", textOnly, writeSubagents},
		{"analyzers", "ID", []string{formatText, formatJSON}, writeAnalyzers},
		{"presets", "", textOnly, writePresets},
		{"formats", "", textOnly, writeFormats},
	}
}

func kindNames() string {
	names := make([]string, 0, len(kinds()))
	for _, listed := range kinds() {
		names = append(names, listed.name)
	}
	return strings.Join(names, "|")
}

func Synopsis() string {
	words := make([]string, 0, len(kinds()))
	for _, listed := range kinds() {
		words = append(words, strings.TrimSpace(listed.name+" "+bracketed(listed.operand)))
	}
	return "[" + strings.Join(words, "|") + "]"
}

func bracketed(operand string) string {
	if operand == "" {
		return ""
	}
	return "[" + operand + "]"
}

func writeList(out io.Writer, req request) error {
	req.format = cmp.Or(req.format, formatText)
	idx := slices.IndexFunc(kinds(), func(listed kind) bool { return listed.name == req.kind })
	if idx < 0 {
		return fmt.Errorf("unknown list kind %q (%s)", req.kind, kindNames())
	}
	chosen := kinds()[idx]
	if req.unenforced && chosen.name != "rules" {
		return fmt.Errorf("list %s: --unenforced applies to rules only", chosen.name)
	}
	if !slices.Contains(chosen.formats, req.format) {
		return fmt.Errorf(
			"list %s: --format %q unsupported (want %s)",
			chosen.name, req.format, strings.Join(chosen.formats, "|"),
		)
	}
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if err := chosen.write(writer, req); err != nil {
		return err
	}
	if flushErr := writer.Flush(); flushErr != nil {
		return fmt.Errorf("flush table: %w", flushErr)
	}
	return nil
}
