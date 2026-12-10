package hook

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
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
