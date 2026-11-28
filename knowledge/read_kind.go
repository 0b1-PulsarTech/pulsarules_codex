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

func ruleID(rule Rule) string             { return rule.ID }
func patternID(pattern Pattern) string    { return pattern.ID }
func workflowID(workflow Workflow) string { return workflow.ID }

type kindSink[Item any] struct {
	byID      *catalog.Catalog[Item]
	bodies    map[string]string
	summaries map[string]string
	idOf      func(Item) string
	optional  bool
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
		item, body, err := readItem[Item](standards, path)
		if err != nil {
			return err
		}
		id := sink.idOf(item)
		if id == "" {
			return fmt.Errorf("%s file %q has empty id", kind, path)
		}
		if !sink.byID.Add(id, item) {
			return fmt.Errorf("duplicate %s id %q", kind, id)
		}
		key := kind.key(id)
		sink.bodies[key] = body
		sink.summaries[key] = firstBlockquote(body)
	}
	return nil
}

func readItem[Item any](standards fs.FS, path string) (Item, string, error) {
	var item Item

	raw, err := fs.ReadFile(standards, path)
	if err != nil {
		return item, "", fmt.Errorf("read %q: %w", path, err)
	}
	meta, body, err := splitFrontmatter(raw)
	if err != nil {
		return item, "", fmt.Errorf("frontmatter %q: %w", path, err)
	}
	if err = safeyaml.Unmarshal(meta, &item); err != nil {
		return item, "", fmt.Errorf("parse %q: %w", path, err)
	}
	return item, body, nil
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
	return nil
}
