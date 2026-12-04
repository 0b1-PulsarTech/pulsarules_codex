package opencode

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

const configFile = "opencode.json"

const schemaURL = "https://opencode.ai/config.json"

func instructionGlobs() []string {
	// Repo root: every host reading AGENTS.md finds opencode's file.
	return []string{"AGENTS.md"}
}

const legacyAgentsInstructionGlob = ".opencode/AGENTS.md"

const legacySkillsInstructionGlob = SkillsSubdir + "/*/SKILL.md"

func WireConfig(projectDir string, servers []mcpserver.Server) error {
	return wire(projectDir, func(doc *jsondoc.Document) error {
		if err := mergeMCP(doc, servers); err != nil {
			return fmt.Errorf("merge gopls mcp: %w", err)
		}
		return nil
	})
}

func WireConfigWithoutMCP(projectDir string) error {
	return wire(projectDir, func(*jsondoc.Document) error { return nil })
}

func wire(projectDir string, mergeServers func(*jsondoc.Document) error) error {
	path := filepath.Join(projectDir, configFile)
	doc, err := jsondoc.Load(path)
	if err != nil {
		return jsondoc.PrefixParse(err, "parse existing opencode.json")
	}
	if !doc.Has("$schema") {
		if err = jsondoc.SetSection(doc, "$schema", schemaURL); err != nil {
			return fmt.Errorf("set schema: %w", err)
		}
	}
	if err = mergeInstructions(doc); err != nil {
		return fmt.Errorf("merge instructions: %w", err)
	}
	if err = mergeSkills(doc); err != nil {
		return fmt.Errorf("merge skills: %w", err)
	}
	if err = mergeServers(doc); err != nil {
		return err
	}
	if err = doc.Save(); err != nil {
		return fmt.Errorf("save %q: %w", path, err)
	}
	return nil
}

func mergeInstructions(doc *jsondoc.Document) error {
	instructions, err := jsondoc.Section[[]string](doc, "instructions")
	if err != nil {
		return jsondoc.PrefixParse(err, "parse existing instructions")
	}
	// Retire the legacy globs a prior install left so a reinstall converges.
	instructions = slices.DeleteFunc(instructions, func(entry string) bool {
		return entry == legacyAgentsInstructionGlob || entry == legacySkillsInstructionGlob
	})
	for _, glob := range instructionGlobs() {
		if !slices.Contains(instructions, glob) {
			instructions = append(instructions, glob)
		}
	}
	return jsondoc.SetSection(doc, "instructions", instructions)
}

type serverEntry struct {
	Command []string `json:"command"`
	Enabled bool     `json:"enabled"`
	Type    string   `json:"type"`
}

func pruneStale(merged map[string]json.RawMessage, servers []mcpserver.Server) (pruned bool) {
	// A managed entry that this plan no longer wires is stale; a user's own is left alone.
	for _, name := range mcpserver.ManagedNames() {
		raw, present := merged[name]
		if !present || slices.ContainsFunc(servers, func(srv mcpserver.Server) bool {
			return srv.Name == name
		}) {
			continue
		}
		var entry serverEntry
		if json.Unmarshal(raw, &entry) == nil && len(entry.Command) > 0 &&
			mcpserver.IsManaged(name, entry.Command[0]) {
			delete(merged, name)
			pruned = true
		}
	}
	return pruned
}

func mergeMCP(doc *jsondoc.Document, servers []mcpserver.Server) error {
	merged, err := jsondoc.Section[map[string]json.RawMessage](doc, "mcp")
	if err != nil {
		// With nothing to write there is nothing to prune from a section we cannot read either.
		if len(servers) == 0 {
			return nil
		}
		return jsondoc.PrefixParse(err, "parse existing mcp")
	}
	if merged == nil && len(servers) == 0 {
		return nil
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	pruned := pruneStale(merged, servers)
	if len(servers) == 0 && !pruned {
		return nil
	}
	for _, srv := range servers {
		entry := serverEntry{
			Type:    "local",
			Command: append([]string{srv.Command}, srv.Args...),
			Enabled: true,
		}
		raw, marshalErr := json.Marshal(entry)
		if marshalErr != nil {
			return fmt.Errorf("marshal %s mcp: %w", srv.Name, marshalErr)
		}
		merged[srv.Name] = raw
	}
	return jsondoc.SetSection(doc, "mcp", merged)
}
