package hook

import (
	"cmp"
	"encoding/json"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/applypatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/readnote"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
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
	PerCall        bool   `json:"per_call"`
	TranscriptPath string `json:"transcript_path"`
	Error          string `json:"error"`
	IsInterrupt    bool   `json:"is_interrupt"`
	// Hosts that put the final reply in the Stop input send it here.
	LastAssistantMessage string `json:"last_assistant_message"`
	ToolInput            struct {
		FilePath   string `json:"file_path"`
		File       string `json:"file"`
		Pattern    string `json:"pattern"`
		Glob       string `json:"glob"`
		Path       string `json:"path"`
		Offset     int    `json:"offset"`
		Limit      int    `json:"limit"`
		Type       string `json:"type"`
		Command    string `json:"command"`
		Skill      string `json:"skill"`
		OldString  string `json:"old_string"`
		NewString  string `json:"new_string"`
		ReplaceAll bool   `json:"replace_all"`
		Content    string `json:"content"`
		Edits      []struct {
			OldString  string `json:"old_string"`
			NewString  string `json:"new_string"`
			ReplaceAll bool   `json:"replace_all"`
		} `json:"edits"`
	} `json:"tool_input"`
	// patchOp is how a Codex patch touches ToolInput.FilePath; the zero value means "not a patch".
	rawToolInput json.RawMessage
	patchOp      applypatch.Op
	patchHunks   []applypatch.Hunk
}

func startsNewTurn(in hookPayload) bool {
	// Per-call hosts fire this row on every model call, so only a new input starts a turn.
	return !in.PerCall ||
		newSessionTracker(in.SessionID).InputChanged(fingerprint([]byte(in.Prompt)))
}

// simplification: a malformed payload degrades to the zero value (handlers
// already treat that as "nothing to do") instead of a decode error. Upgrade
// path: return the error too if a handler needs "malformed" vs "empty".
func decodeHookPayload(payload []byte) hookPayload {
	var in hookPayload
	// Hosts with other field names are translated by dialect.Input before this point.
	_ = json.Unmarshal(payload, &in)
	var raw struct {
		ToolInput json.RawMessage `json:"tool_input"`
	}
	_ = json.Unmarshal(payload, &raw)
	in.rawToolInput = raw.ToolInput
	return in
}

func decodeHookPayloads(payload []byte, dialectName string) []hookPayload {
	in := decodeHookPayload(dialect.Input(dialectName, payload))
	if !dialect.SendsPatches(dialectName) || in.ToolInput.FilePath != "" ||
		!isCodexEditTool(in.ToolName) {
		return []hookPayload{in}
	}
	// Codex and opencode report an edit as patch text in tool_input.command: fan a multi-file patch out.
	edits := applypatch.Edits(in.ToolInput.Command, in.CWD)
	if len(edits) == 0 {
		return []hookPayload{in}
	}
	hunks := applypatch.Hunks(in.ToolInput.Command, in.CWD)
	payloads := make([]hookPayload, 0, len(edits))
	for _, patched := range edits {
		edit := in
		edit.ToolInput.FilePath = patched.Path
		edit.patchOp = patched.Op
		edit.patchHunks = hunks[patched.Path]
		payloads = append(payloads, edit)
	}
	return payloads
}

func isCodexEditTool(name string) bool {
	return name == "apply_patch" || name == "Edit" || name == "Write" || name == "MultiEdit"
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

func (disp *Dispatcher) flushOutput() bool {
	line, err := disp.output.Take()
	if err != nil {
		_, _ = disp.errOut.Write([]byte("hook: " + err.Error() + "\n"))
		return false
	}
	_, err = disp.out.Write(line)
	return err == nil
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

func (in hookPayload) editRequest() steer.EditRequest {
	req := steer.EditRequest{
		CWD: in.CWD, Path: in.ToolInput.FilePath,
		Content: in.ToolInput.Content, IsWrite: in.ToolName == "Write",
		WholeFile: in.patchOp == applypatch.Add,
	}
	if in.ToolInput.OldString != "" || in.ToolInput.NewString != "" {
		req.Replacements = []steer.Replacement{{
			Old: in.ToolInput.OldString, New: in.ToolInput.NewString, All: in.ToolInput.ReplaceAll,
		}}
		if in.ToolInput.OldString == "" {
			req.WholeFile = true
		}
	}
	for _, edit := range in.ToolInput.Edits {
		req.Replacements = append(req.Replacements, steer.Replacement{
			Old: edit.OldString, New: edit.NewString, All: edit.ReplaceAll,
		})
	}
	for _, hunk := range in.patchHunks {
		req.Replacements = append(req.Replacements, steer.Replacement{Old: hunk.Old, New: hunk.New})
	}
	return req
}

func (in hookPayload) readRequest() readnote.Request {
	return readnote.Request{
		Tool: in.ToolName, Path: in.ToolInput.FilePath, Offset: in.ToolInput.Offset,
		Limit: in.ToolInput.Limit, Command: in.ToolInput.Command, CWD: in.CWD,
	}
}

func (in hookPayload) filePath() string { return cmp.Or(in.ToolInput.FilePath, in.ToolInput.File) }

func (in hookPayload) editedPath() string {
	if !in.patchOp.PostEdit() {
		return ""
	}
	return in.ToolInput.FilePath
}
