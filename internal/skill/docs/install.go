package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type InstallResult struct {
	Installed []string
	Skipped   []string
	BackedUp  []string
	Stale     []string
}

type InstallRequest struct {
	IDs          []string
	RouterFilter []string
	Keep         []string
	Ignore       gitignore.Mode
}

func Install(
	idx *knowledge.Index,
	rnd *render.Renderer,
	dest string,
	req InstallRequest,
) (InstallResult, error) {
	result, err := installDocs(
		dest,
		"SKILL.md",
		req,
		func(id string) (string, bool, error) {
			skill, ok := idx.Skill(id)
			if !ok {
				return "", false, nil
			}
			body, renderErr := rnd.RenderSkill(idx, skill, req.RouterFilter)
			if renderErr != nil {
				return "", true, fmt.Errorf("render %q: %w", id, renderErr)
			}
			return body, true, nil
		},
	)
	if err == nil {
		result.Stale = staleSkills(dest, slices.Concat(req.IDs, req.Keep))
	}
	return result, err
}

func staleSkills(dest string, selected []string) []string {
	// A read failure only costs the warning; the install itself already succeeded.
	entries, _ := os.ReadDir(dest)
	var stale []string
	for _, entry := range entries {
		if entry.IsDir() && !slices.Contains(selected, entry.Name()) &&
			isOwnedDoc(filepath.Join(dest, entry.Name()), "SKILL.md") {
			stale = append(stale, entry.Name())
		}
	}
	return stale
}

func InstallWorkflows(
	idx *knowledge.Index,
	rnd *render.Renderer,
	dest string,
	req InstallRequest,
) (InstallResult, error) {
	return installDocs(
		dest,
		"WORKFLOW.md",
		req,
		func(id string) (string, bool, error) {
			wf, ok := idx.Workflow(id)
			if !ok {
				return "", false, nil
			}
			body, renderErr := rnd.RenderWorkflow(idx, wf)
			if renderErr != nil {
				return "", true, fmt.Errorf("render workflow %q: %w", id, renderErr)
			}
			return body, true, nil
		},
	)
}

func installDocs(
	dest, docName string,
	req InstallRequest,
	lookup func(id string) (body string, ok bool, err error),
) (InstallResult, error) {
	var result InstallResult
	for _, id := range req.IDs {
		body, ok, renderErr := lookup(id)
		if renderErr != nil {
			// The render callbacks already wrap their errors with the id; do not wrap again.
			return result, renderErr
		}
		if !ok {
			result.Skipped = append(result.Skipped, id)
			continue
		}
		docBackups, writeErr := Write(filepath.Join(dest, id), docName, body, req.Ignore)
		result.BackedUp = append(result.BackedUp, docBackups...)
		if writeErr != nil {
			return result, fmt.Errorf("install %q: %w", id, writeErr)
		}
		result.Installed = append(result.Installed, id)
	}
	return result, nil
}
