package hook

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/loopguard"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/posturerows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trackerrows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func (disp *Dispatcher) driftNotice(hookPayload) (trigger.Emission, error) {
	notice, _ := knowledgeDriftNotice(disp.projectDir)
	return trigger.Emission{Text: notice}, nil
}

func knowledgeDriftNotice(projectDir string) (string, bool) {
	onDisk, err := knowledge.FingerprintDir(filepath.Join(projectDir, "knowledge"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", false
		}
		return unverifiableNotice(err), true
	}
	embedded, err := knowledge.Fingerprint()
	if err != nil {
		return unverifiableNotice(err), true
	}
	if embedded == onDisk {
		return "", false
	}
	return "The knowledge tree on disk differs from the standards this binary " +
		"embeds, so the skills it renders and the checks it runs are behind the " +
		"source. Rebuild and re-run the installer.", true
}

func unverifiableNotice(err error) string {
	return fmt.Sprintf(
		"Could not verify whether the installed binary matches the knowledge tree: %s.",
		printable.Line(err.Error()),
	)
}

func (disp *Dispatcher) pruneEventLogs(hookPayload) (trigger.Emission, error) {
	const maxAge = 7 * 24 * time.Hour
	err := eventlog.Log{Dir: disp.skillGate().Store.Dir}.Prune(maxAge)
	return trigger.Emission{}, err
}

func sessionContract(disp *Dispatcher) func(hookPayload) (trigger.Emission, error) {
	return func(hookPayload) (trigger.Emission, error) {
		text, err := contract.Session(disp.templates)
		if err != nil {
			return trigger.Emission{}, fmt.Errorf("session contract: %w", err)
		}
		return trigger.Emission{Text: text}, nil
	}
}

func subagentContract(disp *Dispatcher) func(hookPayload) (trigger.Emission, error) {
	return func(hookPayload) (trigger.Emission, error) {
		text, err := contract.Subagent(disp.templates)
		if err != nil {
			return trigger.Emission{}, fmt.Errorf("subagent contract: %w", err)
		}
		return trigger.Emission{Text: text}, nil
	}
}

func (disp *Dispatcher) subagentSteer(hookPayload) (trigger.Emission, error) {
	text, err := disp.steer.SubagentGuide()
	return trigger.Emission{Text: text}, err
}

func (disp *Dispatcher) sessionSteer(hookPayload) (trigger.Emission, error) {
	text, err := disp.steer.SessionGuide()
	return trigger.Emission{Text: text}, err
}

func (disp *Dispatcher) postureRows() []hookRow {
	return posturerows.Rows(posturerows.Spec[hookPayload]{
		Templates: disp.templates,
		IsClaude:  disp.dialect == "" || disp.dialect == dialect.Claude,
		AgentType: func(in hookPayload) string { return in.AgentType },
	})
}

func (disp *Dispatcher) loopRows() []hookRow {
	var settings hookcfg.LoopGuard
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts != nil {
		settings = disp.facts.Hooks().LoopGuard
	}
	return loopguard.Rows(loopguard.Spec[hookPayload]{
		Settings: settings,
		Texts:    disp.templates,
		Log:      eventlog.Log{Dir: disp.skillGate().Store.Dir},
		Failure:  hookPayload.failure,
		Session:  func(in hookPayload) string { return newSessionTracker(in.SessionID).SessionID() },
		Claim: func(in hookPayload) bool {
			return newSessionTracker(
				in.SessionID,
			).OncePerTurn("loop-note-" + trigger.AgentKey(in.Agent()))
		},
		Starts: func(in hookPayload) bool { return !in.PerCall },
		Ends:   func(in hookPayload) bool { return !in.StopHookActive },
	})
}

func (in hookPayload) failure() loopguard.Failure {
	if in.IsInterrupt || in.Error == "" {
		return loopguard.Failure{}
	}
	tool := in.ToolInput
	return loopguard.Failure{
		Tool: in.ToolName, Error: in.Error,
		Input: cmp.Or(
			tool.Command, tool.FilePath, tool.File, tool.Pattern, tool.Path, tool.Skill,
			canonicalJSON(in.rawToolInput),
		),
	}
}

func canonicalJSON(raw json.RawMessage) string {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return string(raw)
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return string(raw)
	}
	return string(canonical)
}

func trackerServer(configured string) string {
	// The value comes from the generated hook script; a malformed one means the default name.
	if trackername.ValidServer(configured) {
		return configured
	}
	return trackername.DefaultServer
}

func (disp *Dispatcher) coordinatorRows() []hookRow {
	keep := []string{"session-compact", "session-end", "user-prompt"}
	bookkeeping := slices.DeleteFunc(
		slices.Concat(disp.sessionRows(), disp.turnRows()),
		func(row hookRow) bool { return !slices.Contains(keep, row.ID) },
	)
	var servers []string
	if lister, isLister := disp.facts.(interface{ mcpNames() []string }); isLister {
		servers = lister.mcpNames()
	}
	return trackerrows.Coordinator(bookkeeping, trackerrows.CoordinatorSpec[hookPayload]{
		Server: disp.trackerServer, Sync: disp.trackerSync(), Texts: disp.templates,
		Prompt:  func(in hookPayload) string { return in.Prompt },
		Tool:    func(in hookPayload) string { return in.ToolName },
		Held:    func(in hookPayload) bool { return in.StopHookActive },
		Servers: servers,
		Command: func(in hookPayload) string { return in.ToolInput.Command },
		Input:   func(in hookPayload) []byte { return in.rawToolInput },
	})
}

func (set factSet) mcpNames() []string { return set.resolver().MCP().Names() }
