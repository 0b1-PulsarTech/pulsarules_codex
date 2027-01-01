package hook

import (
	"fmt"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/guard"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/promptrank"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (disp *Dispatcher) promptRows() []hookRow {
	var settings hookcfg.SkillRank
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts != nil {
		settings = disp.facts.Hooks().SkillRank
	}
	return promptrank.Rows(promptrank.Spec[hookPayload]{
		Index: disp.index, Settings: settings, Facts: disp.facts, Texts: disp.templates,
		IsCodex:    disp.dialect == dialect.Codex,
		IsAntigrav: disp.dialect == dialect.Antigravity,
		Prompt:     func(in hookPayload) string { return in.Prompt },
		Transcript: func(in hookPayload) string { return in.TranscriptPath },
		Suggested: func(in hookPayload, skill string) bool {
			return newSessionTracker(in.SessionID).SessionHas("suggested-" + skill)
		},
		Suggest: func(in hookPayload, skill string) {
			newSessionTracker(in.SessionID).MarkSession("suggested-" + skill)
		},
		Debug: func(msg string, err error) { disp.logger.Debug(msg, "error", err.Error()) },
	})
}

func (disp *Dispatcher) stopWorkDir(cwd string) string {
	// A cwd in another repository must not be judged by this project's mode.
	if cwd != "" && vcs.SameRepository(cwd, disp.projectDir) {
		return cwd
	}
	return disp.projectDir
}

func (disp *Dispatcher) stopEmission(payload hookPayload) (trigger.Emission, error) {
	entered := time.Now()
	repo, err := disp.open(disp.stopWorkDir(payload.CWD))
	if err != nil {
		// Not a repository, or a real git failure: either way the hook
		// stays quiet rather than nagging on every turn.
		return trigger.Emission{}, nil //nolint:nilerr // deliberate: see comment above.
	}
	status, err := repo.WorktreeStatus()
	if err != nil {
		return trigger.Emission{}, fmt.Errorf("read worktree status: %w", err)
	}
	if status.IsClean() {
		return trigger.Emission{}, nil
	}
	result := disp.governanceWithin(payload, repo.Root(), status, entered)
	disp.outcome = stopOutcome{findings: result.count, timedOut: result.timedOut}
	if result.block == "" {
		// Nothing actionable: stay silent rather than nagging about a
		// dirty tree the governance checks have nothing to say about.
		disp.outcome = stopOutcome{}
		return trigger.Emission{}, nil
	}
	header, err := disp.stopHeader(result)
	if err != nil {
		return trigger.Emission{}, err
	}
	context := header + disp.stopBody(status)
	// Codex and opencode pay a model call for it, so the same findings plus an unrelated file change
	// must not block again; Claude only adds context and keeps the full text as its key.
	if disp.dialect == dialect.Codex || disp.dialect == dialect.Opencode {
		return trigger.Emission{Text: context, Key: header}, nil
	}
	return trigger.Emission{Text: context}, nil
}

func (disp *Dispatcher) stopBody(status vcs.Status) string {
	bullets, err := disp.stopChecklist(status)
	if err != nil {
		// The block is the point of the Stop hook; a missing checklist only drops the bullets.
		disp.logger.Warn("stop checklist unavailable", "error", err.Error())
	}
	body := ""
	if bullets != "" {
		body = "\n" + bullets
	}
	return body + "\n\nUncommitted changes:\n" + cappedStatus(status)
}

type stopChecklistFlags struct {
	Go, SQL, YAML, Markdown bool
}

func (disp *Dispatcher) stopChecklist(status vcs.Status) (string, error) {
	present := status.Extensions()
	text, err := disp.templates.Render("hooks/stop-checklist.txt.tmpl", stopChecklistFlags{
		Go: present[".go"], SQL: present[".sql"], YAML: present[".yaml"], Markdown: present[".md"],
	})
	if err != nil || text == "" {
		return "", err
	}
	// Render trims the template, so the bullet indent is added here.
	return "  " + strings.ReplaceAll(text, "\n", "\n  "), nil
}

func (disp *Dispatcher) stopHeader(result governanceResult) (string, error) {
	if result.timedOut {
		return strings.TrimSpace(result.block), nil
	}
	text, err := disp.templates.Text("hooks/stop.txt")
	if err != nil {
		return "", err
	}
	return text + result.block, nil
}

func cappedStatus(status vcs.Status) string {
	const maxListedChanges = 50
	if len(status.Changes) <= maxListedChanges {
		return formatChanges(status.Changes)
	}
	return fmt.Sprintf(
		"%s\n... and %d more",
		formatChanges(status.Changes[:maxListedChanges]), len(status.Changes)-maxListedChanges,
	)
}

func formatChanges(changes []vcs.Change) string {
	lines := make([]string, 0, len(changes))
	for _, change := range changes {
		flags := string([]byte{change.Staging, change.Worktree})
		if change.OldPath != "" {
			lines = append(lines, fmt.Sprintf(
				"%s %s -> %s", flags, printable.Path(change.OldPath), printable.Path(change.Path),
			))
			continue
		}
		lines = append(lines, flags+" "+printable.Path(change.Path))
	}
	return strings.Join(lines, "\n")
}

func BumpToolCalls(payload []byte) (needsDispatch bool) {
	in := decodeHookPayload(payload)
	session := newSessionTracker(in.SessionID)
	agent := trigger.AgentKey(in.Agent())
	// Only a call that may be denied or that follows a deny pays for the full dispatcher.
	if guard.CallsSubagent(in.ToolName) ||
		strings.HasPrefix(in.ToolName, "mcp__") && (session.PendingFor(agent, in.ToolName) ||
			steer.MayDenyByCapability(in.ToolName)) {
		return true
	}
	// The level is not read, so a call under "off" is counted too; no reminder row sees it.
	session.BumpCalls(agent)
	return false
}

func (disp *Dispatcher) followedDeny(in hookPayload) bool {
	return newSessionTracker(in.SessionID).FollowedBy(
		trigger.AgentKey(in.Agent()), in.ToolName, disp.steering().Span(),
	)
}

func (disp *Dispatcher) recordFollowed(in hookPayload) {
	if newSessionTracker(in.SessionID).Spend(trigger.AgentKey(in.Agent())) {
		disp.outcome.isFollowed = true
	}
}

func (disp *Dispatcher) holdsTracker(in hookPayload) bool {
	return in.StopHookActive || disp.dialect == dialect.Opencode
}
