package hook

import (
	"encoding/json"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/applypatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steerrows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/tracker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

type hookPayload struct {
	SessionID      string `json:"session_id"`
	CWD            string `json:"cwd"`
	ToolName       string `json:"tool_name"`
	AgentID        string `json:"agent_id"`
	AgentType      string `json:"agent_type"`
	StopHookActive bool   `json:"stop_hook_active"`
	Source         string `json:"source"`
	Prompt         string `json:"prompt"`
	ToolInput      struct {
		FilePath string `json:"file_path"`
		Pattern  string `json:"pattern"`
		Glob     string `json:"glob"`
		Path     string `json:"path"`
		Type     string `json:"type"`
		Command  string `json:"command"`
		Skill    string `json:"skill"`
	} `json:"tool_input"`
	// patchOp is how a Codex patch touches ToolInput.FilePath; the zero value means "not a patch".
	patchOp applypatch.Op
}

// simplification: a malformed payload degrades to the zero value (handlers
// already treat that as "nothing to do") instead of a decode error. Upgrade
// path: return the error too if a handler needs "malformed" vs "empty".
func decodeHookPayload(payload []byte) hookPayload {
	var in hookPayload
	// The JSON shape must match knowledge/templates/hooks/opencode-plugin.js runHook payload.
	_ = json.Unmarshal(payload, &in)
	return in
}

func decodeHookPayloads(payload []byte, dialectName string) []hookPayload {
	in := decodeHookPayload(payload)
	if dialectName != dialect.Codex || in.ToolInput.FilePath != "" ||
		!isCodexEditTool(in.ToolName) {
		return []hookPayload{in}
	}
	// Codex reports an edit as patch text in tool_input.command: fan a multi-file patch out.
	edits := applypatch.Edits(in.ToolInput.Command, in.CWD)
	if len(edits) == 0 {
		return []hookPayload{in}
	}
	payloads := make([]hookPayload, 0, len(edits))
	for _, patched := range edits {
		edit := in
		edit.ToolInput.FilePath = patched.Path
		edit.patchOp = patched.Op
		payloads = append(payloads, edit)
	}
	return payloads
}

func isCodexEditTool(name string) bool {
	switch name {
	case "apply_patch", "Edit", "Write", "MultiEdit":
		return true
	default:
		return false
	}
}

func (in hookPayload) Agent() string { return in.AgentID }

type hookSink struct{ disp *Dispatcher }

func (sink hookSink) Add(event, text string) { sink.disp.output.Add(event, text) }

func (sink hookSink) Deny(event, reason string) { sink.disp.output.Deny(event, reason) }

func (sink hookSink) Warn(text string) {
	// The logger discards output unless the CLI edge saw PULSARULES_LOG_LEVEL, which no wrapper sets.
	_, _ = fmt.Fprintln(sink.disp.errOut, text)
	sink.disp.logger.Warn(text)
}

func (disp *Dispatcher) flushOutput() {
	line, err := disp.output.Take()
	if err != nil {
		_, _ = disp.errOut.Write([]byte("hook: " + err.Error() + "\n"))
		return
	}
	_, _ = disp.out.Write(line)
}

func (in hookPayload) searchRequest() searchintent.Request {
	return searchintent.Request{
		Tool:    in.ToolName,
		Pattern: in.ToolInput.Pattern,
		Glob:    in.ToolInput.Glob,
		Path:    in.ToolInput.Path,
		Type:    in.ToolInput.Type,
		Command: in.ToolInput.Command,
		CWD:     in.CWD,
	}
}

func (disp *Dispatcher) steering() hookcfg.Steering {
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts == nil {
		return hookcfg.Steering{}
	}
	return disp.facts.Hooks().Steering
}

func (disp *Dispatcher) searchRows() []hookRow {
	steering := disp.steering()
	rows := steerrows.Search(steerrows.Spec[hookPayload]{
		Steer: disp.steer, Window: steering.Span(), Calls: steering.Calls(),
		Search: hookPayload.searchRequest,
	})
	return append(rows, hookRow{
		ID: "commit-seen", Event: "PreToolUse", Mode: "pre-search",
		Tools:  trigger.Tools{Claude: "Bash", Codex: "Bash"},
		Action: trigger.Mark, Mark: trigger.Marker{Name: "edited"},
		Match: func(in hookPayload) bool { return tracker.IsCommit(in.ToolInput.Command) },
	}, hookRow{
		ID: "tool-calls", Event: "PreToolUse", Mode: "tool-calls",
		Tools:  trigger.Tools{Claude: ".*", Codex: ".*"},
		Action: trigger.Count,
	})
}
