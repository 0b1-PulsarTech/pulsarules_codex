package claudelocal

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

type Wiring struct {
	Claude     Claude
	Base       string
	ClaudeJSON string
	Extra      []Named
}

type Result struct {
	Wired    []string
	Notes    []string
	Warnings []string
}

func (res *Result) note(format string, args ...any) {
	res.Notes = append(res.Notes, fmt.Sprintf(format, args...))
}

func (res *Result) warn(format string, args ...any) {
	res.Warnings = append(res.Warnings, fmt.Sprintf(format, args...))
}

func (wiring Wiring) Wire(servers []mcpserver.Server) (Result, error) {
	var res Result
	ours, foreign, err := mcp.Inventory(wiring.Base)
	if err != nil {
		return res, fmt.Errorf("inventory .mcp.json: %w", err)
	}
	local := Read(wiring.ClaudeJSON, wiring.Base)
	owned, recordErr := readRecord(wiring.Base)
	if recordErr != nil {
		res.warn("%v; recording the entries it wires again", recordErr)
	}
	wanted := slices.Concat(namedServers(servers), wiring.Extra)
	for _, srv := range wanted {
		if slices.Contains(foreign, srv.Name) {
			res.warn("%s already defines %s; left that server alone",
				filepath.Join(wiring.Base, ".mcp.json"), srv.Name)
			continue
		}
		if wiring.wireOne(srv, local, owned, &res) {
			res.Wired = append(res.Wired, srv.Name)
		}
	}
	wiring.dropStale(wanted, local, owned, &res)
	if err = owned.save(wiring.Base); err != nil {
		return res, fmt.Errorf("record local scope entries: %w", err)
	}
	// An older install left our entries in .mcp.json; a failed add keeps its entry there.
	leaving := slices.Concat(
		res.Wired,
		slices.DeleteFunc(slices.Clone(ours), func(name string) bool {
			return planned(wanted, name) && !heldLocally(name, local, owned)
		}),
	)
	moved, err := mcp.Migrate(wiring.Base, leaving)
	if err != nil {
		return res, fmt.Errorf("migrate .mcp.json: %w", err)
	}
	if len(moved) > 0 {
		res.note("moved MCP servers (%s) out of %s", strings.Join(moved, ", "),
			filepath.Join(wiring.Base, ".mcp.json"))
	}
	return res, nil
}

func namedServers(servers []mcpserver.Server) []Named {
	named := make([]Named, 0, len(servers))
	for _, srv := range servers {
		named = append(named, Named{Name: srv.Name, Entry: Entry{
			Command: srv.Command, Args: srv.Args, Env: srv.Env, AlwaysLoad: srv.AlwaysLoad,
		}})
	}
	return named
}

func planned(wanted []Named, name string) bool {
	return slices.ContainsFunc(wanted, func(srv Named) bool { return srv.Name == name })
}

func (wiring Wiring) wireOne(
	srv Named, local map[string]Entry, owned record, res *Result,
) bool {
	want := srv.Entry
	have, present := local[srv.Name]
	if present && have.Same(want) {
		// An unrecorded entry equal to ours was the user's first, so uninstall leaves it.
		owned.observe(srv.Name, want, wiring.Base)
		return true
	}
	if present && !owned.owns(srv.Name, have) {
		res.warn("Claude local scope already defines %s; left that server alone", srv.Name)
		return false
	}
	if present {
		if err := wiring.Claude.Remove(wiring.Base, srv.Name); err != nil {
			res.warn("could not replace %s in Claude local scope: %v", srv.Name, err)
			return false
		}
	}
	if err := wiring.Claude.Add(wiring.Base, srv.Name, want); err != nil {
		res.warn("could not add %s to Claude local scope: %v", srv.Name, err)
		delete(owned, srv.Name)
		return false
	}
	owned.own(srv.Name, want, wiring.Base)
	return true
}

func (wiring Wiring) dropStale(
	wanted []Named, local map[string]Entry, owned record, res *Result,
) {
	for _, name := range slices.Sorted(maps.Keys(owned)) {
		if owned.uses(name, wiring.Base) && !planned(wanted, name) {
			wiring.retire(name, local, owned, res)
		}
	}
}

func (wiring Wiring) retire(name string, local map[string]Entry, owned record, res *Result) bool {
	if !owned.isSoleUser(name, wiring.Base) {
		// Claude keys local scope by the repository top, so a sibling project may still use it.
		owned.release(name, wiring.Base)
		return false
	}
	have, present := local[name]
	switch {
	case !present, owned[name].Preexisting:
		delete(owned, name)
	case !owned.owns(name, have):
		res.warn("Claude local scope changed %s since it was installed; left it alone", name)
		delete(owned, name)
	case wiring.Claude == nil:
		res.warn("claude is not on PATH; remove %s by hand: claude mcp remove --scope local %s",
			name, name)
	default:
		if err := wiring.Claude.Remove(wiring.Base, name); err != nil {
			res.warn("could not remove %s from Claude local scope: %v", name, err)
			return false
		}
		delete(owned, name)
		return true
	}
	return false
}

func (wiring Wiring) Unwire() Result {
	var res Result
	owned, err := readRecord(wiring.Base)
	if err != nil {
		res.warn("%v; left in place, remove ours with: claude mcp remove --scope local <name>", err)
		return res
	}
	local := Read(wiring.ClaudeJSON, wiring.Base)
	var removed []string
	for _, name := range slices.Sorted(maps.Keys(owned)) {
		if owned.uses(name, wiring.Base) && wiring.retire(name, local, owned, &res) {
			removed = append(removed, name)
		}
	}
	if err = owned.save(wiring.Base); err != nil {
		res.warn("could not update the Claude local scope record: %v", err)
	}
	if len(removed) > 0 {
		res.note("unwired MCP servers (%s) from Claude local scope", strings.Join(removed, ", "))
	}
	return res
}
