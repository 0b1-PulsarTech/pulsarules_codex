package agents

import (
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type skillRef struct {
	ID, Description string
}

// simplification: "## Stop signs" hardcodes ten prohibitions instead of deriving
// them from `forbidden` clauses, since that needs a renderer walking every rule's
// forbidden section. Upgrade path: build that renderer once the two copies disagree.
type agentsDoc struct {
	IsProjectOnly bool
	ProjectName   string
	HasSection    bool
	HasGo         bool
	Contract      string
	Digest        string
	Skills        []skillRef
}

const FileName = "AGENTS.md"

const (
	retiredAbout = "Describe the project here: what it is, who uses it and where each part lives."
	retiredRun   = "List the real build, test and lint commands here."
)

type Scope string

const (
	ScopeProject Scope = "project"
	ScopeGlobal  Scope = "global"
)

type Request struct {
	Templates fs.FS
	Index     *knowledge.Index
	Selection digest.Selection
	Dir       string
	Scope     Scope
	Profile   Profile
}

func section(about, run string) string {
	var blocks []string
	if about != "" {
		blocks = append(blocks, "## What this repo is\n\n"+about+"\n")
	}
	if run != "" {
		blocks = append(blocks, "## How to run things\n\n"+run+"\n")
	}
	return strings.Join(blocks, "\n")
}

func keeping(scope Scope) ownedfile.Keeping {
	// The posture command appends its block to Codex's global page, which must outlive a reinstall.
	keep := ownedfile.Keeping{Mode: disk.ModeFilePrivate, Trailer: ownedfile.PostureRegion()}
	if scope == ScopeProject {
		keep.Region = ownedfile.Region{
			Begin: "<!-- pulsarules:project begin -->", End: "<!-- pulsarules:project end -->",
		}
		keep.Retired = []byte(section(retiredAbout, retiredRun))
		keep.Adopt = adopt
	}
	return keep
}

func Write(req Request) (ownedfile.Outcome, ownedfile.Ledger, error) {
	templates, projectDir, idx, sel := req.Templates, req.Dir, req.Index, req.Selection
	tmpl, err := template.ParseFS(templates, "docs/AGENTS.md.tmpl")
	if err != nil {
		return ownedfile.Kept, ownedfile.Ledger{}, fmt.Errorf("parse AGENTS.md.tmpl: %w", err)
	}
	contractText, err := contract.Session(templates)
	if err != nil {
		return ownedfile.Kept, ownedfile.Ledger{}, fmt.Errorf("routing contract: %w", err)
	}
	digestText, err := digest.ForSkills(idx, sel, digest.FileBudget)
	if err != nil {
		return ownedfile.Kept, ownedfile.Ledger{}, fmt.Errorf("rules digest: %w", err)
	}
	keep := keeping(req.Scope)
	doc := agentsDoc{
		ProjectName: projectName(projectDir),
		HasSection:  req.Scope == ScopeProject,
		HasGo:       slices.Contains(sel.First, "go"),
		Contract:    contractText,
		Digest:      digestText,
		Skills:      skillRefs(idx, sel.IDs),
	}
	path := filepath.Join(projectDir, FileName)
	// A full page is never cut down: another agent may depend on it.
	doc.IsProjectOnly = req.Profile == ProfileProject && !holdsFullPage(path)
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, doc); err != nil {
		return ownedfile.Kept, ownedfile.Ledger{}, fmt.Errorf("render AGENTS.md: %w", err)
	}
	return ownedfile.WriteKeeping(path, buf.Bytes(), keep)
}

func skillRefs(idx *knowledge.Index, ids []string) []skillRef {
	// Scope to ids so AGENTS.md never lists a skill that was not installed.
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	ordered := idx.SkillsOrdered()
	refs := make([]skillRef, 0, len(ids))
	for _, skill := range ordered {
		if !selected[skill.ID] {
			continue
		}
		refs = append(refs, skillRef{
			ID: skill.ID, Description: knowledge.FirstSentence(skill.Description),
		})
	}
	return refs
}
