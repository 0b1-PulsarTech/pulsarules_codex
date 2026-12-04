package mcp

import (
	"context"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const GoplsBinary = "gopls"

func OnPath(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

func Planned(
	idx *knowledge.Index, languages detect.Set, wired []language.ID,
) (planned, missing []knowledge.Skill) {
	for _, skill := range idx.Generated {
		if !gated(skill, languages) {
			continue
		}
		if len(skill.Languages) > 0 && !servesAny(skill, wired) {
			missing = append(missing, skill)
			continue
		}
		planned = append(planned, skill)
	}
	return planned, missing
}

func servesAny(skill knowledge.Skill, wired []language.ID) bool {
	// A server is wired only for languages whose binary resolved and that settings leave on.
	return slices.ContainsFunc(skill.Languages, func(name string) bool {
		return slices.Contains(wired, language.ID(name))
	})
}

func WithheldIDs(idx *knowledge.Index, languages detect.Set, wired []language.ID) []string {
	planned, _ := Planned(idx, languages, wired)
	var ids []string
	for _, skill := range idx.Generated {
		if !slices.ContainsFunc(
			planned,
			func(item knowledge.Skill) bool { return item.ID == skill.ID },
		) {
			ids = append(ids, skill.ID)
		}
	}
	return ids
}

func GeneratedIDs(idx *knowledge.Index) []string {
	ids := make([]string, len(idx.Generated))
	for pos, skill := range idx.Generated {
		ids[pos] = skill.ID
	}
	return ids
}

func gated(skill knowledge.Skill, languages detect.Set) bool {
	return len(skill.Languages) == 0 ||
		slices.ContainsFunc(skill.Languages, func(name string) bool {
			return languages.Has(detect.Language(name))
		})
}

func Reference(skill knowledge.Skill) (string, error) {
	if len(skill.ReferenceArgs) == 0 {
		return "", nil
	}
	const referenceTimeout = 30 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), referenceTimeout)
	defer cancel()
	result, err := process.Run(ctx, process.Command{Name: skill.Binary, Args: skill.ReferenceArgs})
	if err != nil {
		return "", fmt.Errorf(
			"run %s %s: %w",
			skill.Binary,
			strings.Join(skill.ReferenceArgs, " "),
			err,
		)
	}
	return result.Stdout, nil
}

func GenerateSkill(
	templates fs.FS, skill knowledge.Skill, reference, skillsDir string, ignore gitignore.Mode,
) (backedUp []string, err error) {
	var header []byte
	header, err = fs.ReadFile(templates, "skills/"+skill.ID+".header.md")
	if err != nil {
		return nil, fmt.Errorf("read %s header template: %w", skill.ID, err)
	}
	var doc strings.Builder
	fmt.Fprintf(&doc, "---\nname: %s\ndescription: %s\n---\n\n", skill.ID, skill.Description)
	doc.Write(header)
	if reference != "" {
		fmt.Fprintf(
			&doc,
			"\n## Full %s MCP reference\n\n%s\n",
			skill.Binary,
			strings.TrimSpace(reference),
		)
	}
	backedUp, err = docs.Write(filepath.Join(skillsDir, skill.ID), "SKILL.md", doc.String(), ignore)
	if err != nil {
		return backedUp, fmt.Errorf("write %s skill: %w", skill.ID, err)
	}
	return backedUp, nil
}
