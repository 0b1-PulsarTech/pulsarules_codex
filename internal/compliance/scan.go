package compliance

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
)

type run struct {
	session  string
	agentID  string
	agent    string
	calls    []Call
	steerIDs []string
	guides   []int
}

type entry struct {
	Type       string          `json:"type"`
	CWD        string          `json:"cwd"`
	Timestamp  string          `json:"timestamp"`
	Message    json.RawMessage `json:"message"`
	Attachment struct {
		Type      string          `json:"type"`
		HookName  string          `json:"hookName"`
		ToolUseID string          `json:"toolUseID"`
		Content   json.RawMessage `json:"content"`
	} `json:"attachment"`
}

type block struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
		Command  string `json:"command"`
		Query    string `json:"query"`
		Offset   int    `json:"offset"`
		Limit    int    `json:"limit"`
	} `json:"input"`
}

func (one block) call(cwd string) Call {
	out := Call{
		ID: one.ID, Tool: one.Name, Query: one.Input.Query, CWD: cwd, Command: one.Input.Command,
		Path: one.Input.FilePath, Bounded: one.Input.Offset > 0 || one.Input.Limit > 0,
		Offset: one.Input.Offset, Limit: one.Input.Limit,
	}
	if out.Path == "" {
		out.Path = one.Input.Path
	}
	for _, segment := range shellcmd.Segments(one.Input.Command) {
		words := shellcmd.Effective(segment)
		if len(words) == 0 {
			continue
		}
		out.Heads = append(out.Heads, filepath.Base(words[0]))
		out.Words = append(out.Words, words[1:]...)
	}
	return out
}

func (entry entry) steersAt(prefix string) bool {
	hook := entry.Attachment
	return entry.Type == "attachment" && hook.Type == "hook_additional_context" &&
		strings.HasPrefix(hook.HookName, prefix) && bytes.Contains(hook.Content, []byte("mcp__"))
}

func (entry entry) blocks() []block {
	var msg struct {
		Content []block `json:"content"`
	}
	if entry.Type != "assistant" || json.Unmarshal(entry.Message, &msg) != nil {
		return nil
	}
	return msg.Content
}

func readRun(root *os.Root, name string, since time.Time) (found run, err error) {
	var file *os.File
	if file, err = root.Open(name); err != nil {
		return run{}, fmt.Errorf("open transcript: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	found = run{
		session: strings.TrimSuffix(path.Base(name), ".jsonl"),
		agent:   spend.AgentOf(root, name),
	}
	if found.agent != spend.MainAgent {
		found.session = strings.Split(name, "/")[0]
		found.agentID = strings.TrimPrefix(strings.TrimSuffix(path.Base(name), ".jsonl"), "agent-")
	}
	reader := bufio.NewReader(file)
	for {
		raw, readErr := reader.ReadBytes('\n')
		found.add(raw, since)
		if errors.Is(readErr, io.EOF) {
			return found, nil
		}
		if readErr != nil {
			return run{}, fmt.Errorf("read transcript: %w", readErr)
		}
	}
}

func (found *run) add(raw []byte, since time.Time) {
	var one entry
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &one) != nil {
		return
	}
	if stamp, err := time.Parse(time.RFC3339, one.Timestamp); err != nil || stamp.Before(since) {
		return
	}
	if one.steersAt("PreToolUse:") {
		found.steerIDs = append(found.steerIDs, one.Attachment.ToolUseID)
	}
	// A guide judges the calls after its own place in the transcript.
	// SessionStart guides the main agent, SubagentStart a subagent.
	if one.steersAt("SessionStart") && found.agent == spend.MainAgent ||
		one.steersAt("SubagentStart") && found.agent != spend.MainAgent {
		found.guides = append(found.guides, len(found.calls))
	}
	for _, item := range one.blocks() {
		if item.Type == "tool_use" {
			found.calls = append(found.calls, item.call(one.CWD))
		}
	}
}

func listRuns(root *os.Root, since time.Time) ([]run, error) {
	mains, err := fs.Glob(root.FS(), "*.jsonl")
	if err != nil {
		return nil, fmt.Errorf("glob transcripts: %w", err)
	}
	subs, err := fs.Glob(root.FS(), "*/subagents/*.jsonl")
	if err != nil {
		return nil, fmt.Errorf("glob subagent transcripts: %w", err)
	}
	var runs []run
	for _, name := range append(mains, subs...) {
		found, readErr := readRun(root, name, since)
		if readErr != nil {
			return nil, readErr
		}
		runs = append(runs, found)
	}
	return runs, nil
}
