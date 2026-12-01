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
	idx *knowledge.Index, languages detect.Set,
) (planned, missing []knowledge.Skill) {
	for _, skill := range idx.Generated {
		if !gated(skill, languages) {
			continue
		}
		if skill.Binary == "" || OnPath(skill.Binary) {
			planned = append(planned, skill)
			continue
		}
		missing = append(missing, skill)
	}
	return planned, missing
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
