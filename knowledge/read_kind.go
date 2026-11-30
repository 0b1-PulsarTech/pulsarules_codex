package knowledge

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/catalog"
)

type kindPresence int

const (
	kindsRequired kindPresence = iota
	kindsOptional
)

func loadKinds(standards fs.FS, idx *Index, presence kindPresence) error {
	optional := presence == kindsOptional
	kindLoaders := []struct {
		kind Kind
		load func(fs.FS) error
	}{
		{KindRule, func(fsys fs.FS) error {
			return readKind(fsys, KindRule, kindSink[Rule]{
				byID: &idx.rules, optional: optional, withPath: ruleWithPath,
				store: idx, idOf: ruleID,
			})
		}},
		{KindPattern, func(fsys fs.FS) error {
			return readKind(fsys, KindPattern, kindSink[Pattern]{
				byID: &idx.patterns, optional: optional, store: idx, idOf: patternID,
			})
		}},
		{KindWorkflow, func(fsys fs.FS) error {
			return readKind(fsys, KindWorkflow, kindSink[Workflow]{
				byID: &idx.workflows, optional: optional, store: idx, idOf: workflowID,
			})
		}},
		{KindSubagent, func(fsys fs.FS) error {
			// Always optional: a tree or fixture without agents is valid.
			return readKind(fsys, KindSubagent, kindSink[Subagent]{
				byID: &idx.subagents, optional: true, strict: true, withPath: subagentWithPath,
				store: idx, idOf: subagentID,
			})
		}},
	}
	for _, loader := range kindLoaders {
		if err := loader.load(standards); err != nil {
			return fmt.Errorf("load %s: %w", loader.kind, err)
		}
	}
	return nil
}

func ruleID(rule Rule) string             { return rule.ID }
func patternID(pattern Pattern) string    { return pattern.ID }
func workflowID(workflow Workflow) string { return workflow.ID }
func subagentID(agent Subagent) string    { return agent.ID }

func subagentWithPath(agent Subagent, path string) Subagent {
	agent.Path = path
	return agent
}

type kindSink[Item any] struct {
	byID     *catalog.Catalog[Item]
	store    *Index
	idOf     func(Item) string
	optional bool
	strict   bool
	withPath func(Item, string) Item
}

func readKind[Item any](standards fs.FS, kind Kind, sink kindSink[Item]) error {
	paths, pathsErr := markdownPaths(standards, string(kind))
	if sink.optional && errors.Is(pathsErr, fs.ErrNotExist) {
		// An overlay carries only the kinds it needs; the public tree has all of them.
		return nil
	}
	if pathsErr != nil {
		return pathsErr
	}
	for _, path := range paths {
		parsed, err := readItemWith[Item](standards, path, sink.decoder())
		if err != nil {
			return err
		}
		item := parsed.item
		if sink.withPath != nil {
			item = sink.withPath(item, path)
		}
		id := sink.idOf(item)
		if id == "" {
			return fmt.Errorf("%s file %q has empty id", kind, path)
		}
		if !sink.byID.Add(id, item) {
			return fmt.Errorf("duplicate %s id %q", kind, id)
		}
		key := kind.key(id)
		sink.store.bodies[key], sink.store.offsets[key] = parsed.body, parsed.lines
		sink.store.summaries[key] = firstBlockquote(parsed.body)
	}
	return nil
}

func (sink kindSink[Item]) decoder() func([]byte, any) error {
	if sink.strict {
		return safeyaml.UnmarshalStrict
	}
	return safeyaml.Unmarshal
}

type parsedItem[Item any] struct {
	item  Item
	body  string
	lines int
}

func readItemWith[Item any](
	standards fs.FS, path string, decode func([]byte, any) error,
) (parsedItem[Item], error) {
	var item Item

	raw, err := fs.ReadFile(standards, path)
	if err != nil {
		return parsedItem[Item]{}, fmt.Errorf("read %q: %w", path, err)
	}
	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return parsedItem[Item]{}, fmt.Errorf("frontmatter %q: %w", path, err)
	}
	if err = decode(meta, &item); err != nil {
		return parsedItem[Item]{}, fmt.Errorf("parse %q: %w", path, err)
	}
	// The body starts after the frontmatter; reports use file-relative lines.
	lines := strings.Count(string(raw), "\n") - strings.Count(body, "\n")
	return parsedItem[Item]{item: item, body: body, lines: lines}, nil
}

func markdownPaths(fsys fs.FS, dir string) ([]string, error) {
	var paths []string
	err := fs.WalkDir(fsys, dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") ||
			entry.Name() == "README.md" {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %q: %w", dir, err)
	}
	sort.Strings(paths)
	return paths, nil
}

func readSkills(standards fs.FS, idx *Index) error {
	raw, err := fs.ReadFile(standards, "skills.yaml")
	if err != nil {
		return fmt.Errorf("read skills.yaml: %w", err)
	}
	var loaded skillsFile
	if err = safeyaml.Unmarshal(raw, &loaded); err != nil {
		return fmt.Errorf("parse skills.yaml: %w", err)
	}
	for _, skill := range loaded.Skills {
		if !idx.skills.Add(skill.ID, skill) {
			return fmt.Errorf("duplicate skill id %q", skill.ID)
		}
	}
	idx.Generated = loaded.Generated
	return nil
}
