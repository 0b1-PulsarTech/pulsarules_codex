package trigger

import (
	"slices"
	"strings"
)

type Wiring struct {
	Event      string
	Mode       string
	Claude     string
	Codex      string
	Timeout    int
	ClaudeOnly bool
	Tracker    bool
}

func WiringOf[Input Payload](rows []Row[Input]) []Wiring {
	var wirings []Wiring
	for _, row := range rows {
		if row.Mode == "" {
			continue
		}
		at := slices.IndexFunc(wirings, func(wire Wiring) bool { return wire.Mode == row.Mode })
		if at < 0 {
			wirings = append(wirings, Wiring{Event: row.Event, Mode: row.Mode})
			at = len(wirings) - 1
		}
		wirings[at].merge(rowWiring{
			tools: row.Tools, timeout: row.Timeout,
			tracker: row.Tracker, claudeOnly: row.ClaudeOnly,
		})
	}
	return wirings
}

type rowWiring struct {
	tools      Tools
	timeout    int
	tracker    bool
	claudeOnly bool
}

func (wire *Wiring) merge(row rowWiring) {
	wire.Claude = union(wire.Claude, row.tools.Claude, "|")
	wire.Codex = union(wire.Codex, row.tools.Codex, "")
	wire.Timeout = max(wire.Timeout, row.timeout)
	wire.Tracker = wire.Tracker || row.tracker
	// Codex tools only accumulate, so any row with a Codex matcher keeps the mode on Codex.
	wire.ClaudeOnly = wire.Codex == "" && (wire.ClaudeOnly || row.claudeOnly || wire.Claude != "")
}

func union(have, add, split string) string {
	var parts []string
	if have != "" {
		parts = splitAll(have, split)
	}
	for _, part := range splitAll(add, split) {
		if part != "" && !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "|")
}

func splitAll(text, split string) []string {
	if split == "" {
		return []string{text}
	}
	return strings.Split(text, split)
}
