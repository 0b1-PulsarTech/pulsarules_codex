package host

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/docs"
)

type docKind struct {
	noun      string
	docName   string
	installed string
	skipped   string
	removed   string
}

func skillKind() docKind {
	return docKind{
		noun:      "skills",
		docName:   "SKILL.md",
		installed: "installed: %s",
		skipped:   "skipped (unknown skill): %s",
		removed:   "removed: %s",
	}
}

func workflowKind() docKind {
	return docKind{
		noun:      "workflows",
		docName:   "WORKFLOW.md",
		installed: "installed workflow: %s",
		skipped:   "skipped workflow (unknown): %s",
		removed:   "removed workflow: %s",
	}
}

func installSkills(ctx Context, dest string, report *Report) error {
	if ctx.KeepSkills {
		return nil
	}
	if err := pruneVendored(ctx, dest, report); err != nil {
		return err
	}
	result, err := docs.Install(
		ctx.Index, ctx.Renderer, dest,
		docs.InstallRequest{
			IDs: ctx.IDs,
			Keep: slices.Concat(
				mcp.GeneratedIDs(ctx.Index),
				mcp.PlanVendored(servedLanguages(ctx)).Install,
			),
			RouterFilter: ctx.RouterFilter,
			Ignore:       ctx.Ignore,
		},
	)
	return reportInstalled(skillKind(), dest, result, err, report)
}

func pruneVendored(ctx Context, dest string, report *Report) error {
	served := servedLanguages(ctx)
	keep := mcp.PlanVendored(served).Install
	withheld := mcp.WithheldIDs(ctx.Index, ctx.Languages, wiredLanguages(ctx))
	result, err := docs.RemoveWhere(dest, skillKind().docName, func(id string) bool {
		isVendored := strings.HasPrefix(id, mcp.VendoredPrefix) && !slices.Contains(keep, id)
		isPruned := ctx.PruneLanguages && ctx.languages().Deselected(id)
		isUnserved := isVendored || slices.Contains(withheld, id)
		return isUnserved && !ctx.KeepUnserved || isPruned
	})
	if err != nil {
		return fmt.Errorf("prune agent-lsp skills in %q: %w", dest, err)
	}
	for _, id := range result.Removed {
		report.Note("pruned: %s", filepath.Join(dest, id))
	}
	report.Merge(result.Report())
	if !ctx.PruneLanguages {
		kept := docs.OwnedWhere(dest, skillKind().docName, ctx.languages().Deselected)
		ctx.noteKept(kept, report)
	}
	return nil
}

func servedLanguages(ctx Context) []language.ID {
	return mcp.ServedLanguages(ctx.Languages, ctx.MCPSettings)
}

func wiredLanguages(ctx Context) []language.ID {
	return mcp.WiredLanguages(ctx.Languages, ctx.MCPSettings)
}

func vendoredSkills(ctx Context, dest string, report *Report) error {
	plan := mcp.PlanVendored(servedLanguages(ctx))
	backedUp, err := mcp.WriteVendored(dest, plan.Install, ctx.Ignore)
	ledger := ownedfile.Ledger{BackedUp: backedUp}
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("write agent-lsp skills: %w", err)
	}
	if len(plan.Skipped) > 0 {
		report.Note(
			"skipped agent-lsp skills whose tools the backing servers do not run reliably: %s",
			strings.Join(plan.Skipped, ", "),
		)
	}
	return nil
}

func installWorkflows(ctx Context, dest string, report *Report) error {
	wfIDs := workflowsForSkills(ctx.Index, ctx.IDs)
	if ctx.KeepSkills || len(wfIDs) == 0 {
		return nil
	}
	result, err := docs.InstallWorkflows(
		ctx.Index, ctx.Renderer, dest, docs.InstallRequest{IDs: wfIDs, Ignore: ctx.Ignore},
	)
	return reportInstalled(workflowKind(), dest, result, err, report)
}

func reportInstalled(
	kind docKind, dest string, result docs.InstallResult, err error, report *Report,
) error {
	// Backups made before a later id failed still reach the report.
	ledger := ownedfile.Ledger{BackedUp: result.BackedUp}
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("render %s to %q: %w", kind.noun, dest, err)
	}
	for _, id := range result.Installed {
		report.Note(kind.installed, filepath.Join(dest, id))
	}
	for _, id := range result.Skipped {
		report.Warn(kind.skipped, id)
	}
	for _, id := range result.Stale {
		report.Warn(
			"%s is owned by pulsarules but not in this selection (left by an earlier install?)",
			filepath.Join(dest, id),
		)
	}
	return nil
}

func removeSkills(dest string, report *Report) error {
	return removeKind(skillKind(), dest, report)
}

func removeWorkflows(dest string, report *Report) error {
	return removeKind(workflowKind(), dest, report)
}

func removeKind(kind docKind, dest string, report *Report) error {
	result, err := docs.Remove(dest, kind.docName)
	if err != nil {
		return fmt.Errorf("remove %s from %q: %w", kind.noun, dest, err)
	}
	for _, id := range result.Removed {
		report.Note(kind.removed, filepath.Join(dest, id))
	}
	report.Merge(result.Report())
	return nil
}
