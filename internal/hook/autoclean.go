package hook

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/remindonce"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/throwsite"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/invisible"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/invisible/cleaner"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectroot"
)

func (disp *Dispatcher) throwEmission(in hookPayload) (trigger.Emission, error) {
	filePath := in.ToolInput.FilePath
	ext := filepath.Ext(filePath)
	resolved, err := projectroot.ResolveInside(disp.projectDir, filePath)
	if err != nil {
		disp.debugThrowSkip(filePath, err.Error())
		return trigger.Emission{}, nil
	}
	if reason := projectroot.StatGate(resolved); reason != "" {
		disp.debugThrowSkip(filePath, reason)
		return trigger.Emission{}, nil
	}
	src, err := os.ReadFile(resolved) //nolint:gosec // resolved by ResolveInside.
	if err != nil {
		disp.debugThrowSkip(filePath, err.Error())
		return trigger.Emission{}, nil
	}
	hits := disp.throws.Scan(ext, string(src))
	if len(hits) == 0 {
		return trigger.Emission{}, nil
	}
	// A skill that is not installed here must not be named, as in the checklist.
	skill := disp.throws.SkillFor(ext)
	if !disp.facts.SkillInstalled(skill) {
		skill = ""
	}
	return trigger.Emission{
		Text: throwsite.Notice(printable.Path(filepath.Base(filePath)), hits, skill),
	}, nil
}

func (disp *Dispatcher) debugThrowSkip(filePath, reason string) {
	disp.logger.Debug("throw scan skipped", "path", filePath, "reason", reason)
}

func (disp *Dispatcher) fileAnalysisEmission(in hookPayload) (trigger.Emission, error) {
	const budget = time.Second
	disp.reminders = nil
	if !disp.facts.Hooks().PostEdit.Enabled() || disp.reviews.File == nil {
		return trigger.Emission{}, nil
	}
	file := in.ToolInput.FilePath
	if !filepath.IsAbs(file) {
		file = filepath.Join(cmp.Or(in.CWD, disp.projectDir), file)
	}
	found, finished := review.Within(budget, func() review.Findings {
		return disp.reviews.File(disp.projectDir, file)
	})
	// An unfinished run reports no findings, but its edit still counts toward the threshold.
	if !disp.gateOff() {
		if err := disp.skillGate().Observe(disp.gateCall(in), found); err != nil {
			disp.logger.Debug("skill gate state not saved", "error", err.Error())
		}
	}
	if !finished {
		return trigger.Emission{}, nil
	}
	disp.reminders = found.Reminders
	return trigger.Emission{Text: disp.newsOf(in, found)}, nil
}

func (in hookPayload) perAgent(key string) string {
	return trigger.AgentKey(in.Agent()) + " " + key
}

func (in hookPayload) extensionPerAgent() string {
	return in.perAgent(filepath.Ext(in.ToolInput.FilePath))
}

func (disp *Dispatcher) newsOf(in hookPayload, found review.Findings) string {
	if found.News == nil || in.SessionID == "" {
		return found.Text
	}
	session, agent := newSessionTracker(in.SessionID), trigger.AgentKey(in.Agent())
	return disp.ledger.Offer(session.Reminders, agent, found.News)
}

func (disp *Dispatcher) editReviewRows() []hookRow {
	const event, mode = "PostToolUse", "post-edit"
	tools := trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools}
	edited := func(in hookPayload) bool {
		return in.patchOp.PostEdit() && in.ToolInput.FilePath != ""
	}
	return []hookRow{
		{
			ID: "post-edit-analysis", Event: event, Mode: mode,
			Tools: tools, Frequency: trigger.OncePerContent, Match: edited,
			// Per agent too: a subagent has not read what the main agent was told.
			Key:     func(in hookPayload) string { return in.perAgent(in.ToolInput.FilePath) },
			Produce: disp.fileAnalysisEmission,
		},
		{
			ID: "post-edit-reminder", Event: event, Mode: mode,
			Tools: tools, Match: edited, Produce: disp.reminderEmission,
		},
	}
}

func (disp *Dispatcher) reminderEmission(in hookPayload) (trigger.Emission, error) {
	hits := disp.reminders
	disp.reminders = nil
	if len(hits) == 0 || in.SessionID == "" {
		return trigger.Emission{}, nil
	}
	file := in.ToolInput.FilePath
	if !filepath.IsAbs(file) {
		file = filepath.Join(cmp.Or(in.CWD, disp.projectDir), file)
	}
	after, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		disp.logger.Debug("reminder skipped", "path", file, "error", err.Error())
		return trigger.Emission{}, nil
	}
	session := newSessionTracker(in.SessionID)
	picked := remindonce.Pick(
		hits, remindonce.Spans(in.editRequest(), string(after)), func(key string) bool {
			return session.SayOnce(trigger.AgentKey(in.Agent()), key)
		},
	)
	return trigger.Emission{Text: remindonce.Notice(picked)}, nil
}

func (disp *Dispatcher) autoCleanEdited(filePath string) string {
	root := disp.projectDir
	if root == "" || filePath == "" {
		return ""
	}
	report, err := cleaner.New(root).CleanFile(filePath)
	if err != nil {
		disp.logger.Debug("auto-clean skipped", "path", filePath, "error", err.Error())
		return ""
	}
	if !report.Changed {
		return ""
	}
	return cleanNotice(report)
}

func cleanNotice(report cleaner.Report) string {
	var out strings.Builder
	fmt.Fprintf(&out, "pulsarules removed %d invisible marker(s) from %s:\n",
		len(report.Acted), printable.Path(report.Path))
	for _, acted := range report.Acted {
		verb := "removed"
		if acted.Class == invisible.ClassSpace {
			verb = "replaced with a space"
		}
		fmt.Fprintf(&out, "  line %d  U+%04X %s (%s)\n", acted.Line, acted.Rune, acted.Name, verb)
	}
	out.WriteString("The file on disk changed after your write. Re-read it before your next edit.")
	return out.String()
}
