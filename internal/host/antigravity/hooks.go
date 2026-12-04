package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

type handler struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout,omitempty"`
}

type toolEntry struct {
	Matcher string    `json:"matcher"`
	Hooks   []handler `json:"hooks"`
}

type hookEntry struct {
	SessionStart  []handler   `json:"SessionStart"`
	PreInvocation []handler   `json:"PreInvocation"`
	PreToolUse    []toolEntry `json:"PreToolUse"`
	Stop          []handler   `json:"Stop"`
}

func (scope Scope) entry() hookEntry {
	const (
		editMatcher      = "write_file|edit_file"
		modeSessionStart = "session-start"
		modePreEdit      = "pre-edit"
		modeUserPrompt   = "user-prompt"
		modeStop         = "stop"
	)
	command := func(mode string) handler {
		return handler{Type: "command", Command: scope.hookCommand(mode), Timeout: timeoutOf(mode)}
	}
	return hookEntry{
		SessionStart:  []handler{command(modeSessionStart)},
		PreInvocation: []handler{command(modeUserPrompt)},
		PreToolUse:    []toolEntry{{Matcher: editMatcher, Hooks: []handler{command(modePreEdit)}}},
		Stop:          []handler{command(modeStop)},
	}
}

func timeoutOf(mode string) int {
	for _, event := range hook.Events() {
		if event.Mode == mode {
			return event.Timeout
		}
	}
	return 0
}

func HookIgnoredEntries() []string {
	return []string{
		ProjectDir + "/" + hookset.BinSubdir + "/", ProjectDir + "/" + LogFileName,
		ProjectDir + "/" + HooksOriginFile, ProjectDir + "/" + hookset.HooksSubdir + "/",
	}
}

func (scope Scope) isOurHook(raw []byte) bool {
	var found hookEntry
	if json.Unmarshal(raw, &found) != nil {
		return false
	}
	foundJSON, foundErr := json.Marshal(found)
	ourJSON, ourErr := json.Marshal(scope.entry())
	return foundErr == nil && ourErr == nil && bytes.Equal(foundJSON, ourJSON)
}

func WireHooks(scope Scope) (isClashed bool, err error) {
	doc, loadErr := jsondoc.Load(scope.Hooks())
	if loadErr != nil {
		return false, jsondoc.PrefixParse(loadErr, "parse existing "+HooksFile)
	}
	// A user's own hook under the managed name is theirs to keep.
	if raw, present := doc.Raw(HookName); present && !scope.isOurHook(raw) {
		return true, nil
	}
	if err = jsondoc.SetSection(doc, HookName, scope.entry()); err != nil {
		return false, fmt.Errorf("set %s: %w", HookName, err)
	}
	return false, saveDoc(doc, scope.hooksFile())
}

func UnwireHooks(scope Scope) (changed bool, err error) {
	raw, readErr := disk.ReadOptional(scope.Hooks())
	if readErr != nil {
		return false, readErr
	}
	// A blank file is one install accepted, and it holds nothing of ours.
	if len(bytes.TrimSpace(raw)) == 0 {
		return false, nil
	}
	doc, loadErr := jsondoc.LoadForRemoval(scope.Hooks())
	if loadErr != nil {
		return false, loadErr
	}
	entry, present := doc.Raw(HookName)
	if !present || !scope.isOurHook(entry) {
		return false, nil
	}
	doc.Delete(HookName)
	if err = settle(doc, scope.hooksFile()); err != nil {
		return false, fmt.Errorf("write hooks config: %w", err)
	}
	return true, nil
}
