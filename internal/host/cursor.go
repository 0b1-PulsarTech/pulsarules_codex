package host

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agentfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/cursor"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

const cursorRootDir = ".cursor"

type cursorTarget struct{}

var _ Target = cursorTarget{}

func (cursorTarget) Name() string { return "cursor" }

func (cursorTarget) ProjectOnly() {}

func (cursorTarget) Present(base string) bool {
	_, err := os.Stat(filepath.Join(base, cursor.RulesDir))
	return err == nil
}

func (cursorTarget) Install(ctx Context) (Report, error) {
	var report Report
	if err := writeCursorPointer(ctx, &report); err != nil {
		return report, err
	}
	if err := writeCursorRules(ctx, &report); err != nil {
		return report, err
	}
	agentsDir := agentfile.Dir(filepath.Join(ctx.Base, cursorRootDir))
	if err := installSubagents(ctx, subagent.HostCursor, agentsDir, &report); err != nil {
		return report, err
	}
	return report, nil
}

func writeCursorPointer(ctx Context, report *Report) error {
	contractText, err := contract.Session(ctx.Templates)
	if err != nil {
		return fmt.Errorf("routing contract: %w", err)
	}
	body := buildPointerBody(contractText)
	return writeCursorFile(ctx.Base, cursor.PointerID, body, report)
}

func buildPointerBody(contractText string) string {
	const pointerDescription = "Mandatory pulsarules_codex engineering contract - read before " +
		"any source, SQL or config change"
	// Only this rule is alwaysApply: Cursor injects those into every request (~2000 token cap).
	return fmt.Sprintf(
		"---\ndescription: %s\nglobs:\nalwaysApply: true\n---\n"+
			"<!-- %s -->\n\n"+
			"# pulsarules_codex engineering contract\n\n%s\n\n"+
			"Skill rules under %s are pulled in on demand by Cursor, matched against "+
			"each rule's description; this is the only always-applied rule, kept small "+
			"on purpose (Cursor recommends always-applied content stay near 2000 tokens).\n",
		pointerDescription, ownedfile.Marker, contractText, cursor.RulesDir,
	)
}

func writeCursorRules(ctx Context, report *Report) error {
	for _, id := range ctx.IDs {
		skill, ok := ctx.Index.Skill(id)
		if !ok {
			report.Warn("skipped (unknown skill): %s", id)
			continue
		}
		body, err := ctx.Renderer.RenderSkillCursor(ctx.Index, skill, ctx.RouterFilter)
		if err != nil {
			return fmt.Errorf("render %q: %w", id, err)
		}
		if err = writeCursorFile(ctx.Base, id, body, report); err != nil {
			return err
		}
	}
	return pruneCursorRules(ctx, report)
}

func pruneCursorRules(ctx Context, report *Report) error {
	deselected := ctx.languages().Deselected
	if !ctx.PruneLanguages {
		ctx.noteKept(cursor.OwnedRules(ctx.Base, deselected), report)
		return nil
	}
	removed, ledger, err := cursor.RemoveRulesWhere(ctx.Base, deselected)
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("prune cursor rules: %w", err)
	}
	for _, id := range removed {
		report.Note("pruned: %s", filepath.Join(ctx.Base, cursor.RulesDir, id+".mdc"))
	}
	return nil
}

func writeCursorFile(base, id, body string, report *Report) error {
	outcome, ledger, err := cursor.WriteRule(base, id, body)
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("write cursor rule %q: %w", id, err)
	}
	path := filepath.Join(base, cursor.RulesDir, id+".mdc")
	report.Merge(outcome.ReportWrite(path, "installed: %s"))
	return nil
}

func (cursorTarget) Uninstall(ctx UninstallContext) (Report, error) {
	var report Report
	if ctx.KeepSkills {
		return report, nil
	}
	removed, ledger, err := cursor.RemoveRules(ctx.Base)
	report.Merge(ledger.Report())
	if err != nil {
		return report, fmt.Errorf("remove cursor rules: %w", err)
	}
	dir := filepath.Join(ctx.Base, cursor.RulesDir)
	for _, id := range removed {
		report.Note("removed: %s", filepath.Join(dir, id+".mdc"))
	}
	agentsDir := agentfile.Dir(filepath.Join(ctx.Base, cursorRootDir))
	if err = agentfile.Remove(ctx.Index, agentsDir, &report); err != nil {
		return report, err
	}
	// Only the empty root is reaped: a user's own files keep it.
	if err = disk.RemoveEmptyDir(filepath.Join(ctx.Base, cursorRootDir)); err != nil {
		return report, fmt.Errorf("remove empty cursor dir: %w", err)
	}
	return report, nil
}
