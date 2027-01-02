package spend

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
	"strings"
	"time"
)

const MainAgent = "main"

func Read(dir string, since time.Time) (turns []Turn, skipped int, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(dir); err != nil {
		return nil, 0, fmt.Errorf("open transcripts: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	var names, subs []string
	if names, err = fs.Glob(root.FS(), "*.jsonl"); err != nil {
		return nil, 0, fmt.Errorf("glob transcripts: %w", err)
	}
	if subs, err = fs.Glob(root.FS(), "*/subagents/*.jsonl"); err != nil {
		return nil, 0, fmt.Errorf("glob subagent transcripts: %w", err)
	}
	state := &reading{since: since, byMessage: map[string]int{}, uses: map[string]useRef{}}
	for _, name := range append(names, subs...) {
		if err = state.readFile(root, name); err != nil {
			return nil, 0, err
		}
	}
	return state.turns, state.skipped, nil
}

type reading struct {
	since     time.Time
	byMessage map[string]int
	uses      map[string]useRef
	turns     []Turn
	skipped   int
	thread    string
}

func AgentOf(root *os.Root, name string) string {
	if !strings.Contains(name, "/subagents/") {
		return MainAgent
	}
	raw, err := fs.ReadFile(root.FS(), strings.TrimSuffix(name, ".jsonl")+".meta.json")
	if err != nil {
		return "unknown"
	}
	var meta struct {
		AgentType string `json:"agentType"`
	}
	if json.Unmarshal(raw, &meta) != nil || meta.AgentType == "" {
		return "unknown"
	}
	return meta.AgentType
}

func (state *reading) readFile(root *os.Root, name string) (err error) {
	var file *os.File
	if file, err = root.Open(name); err != nil {
		return fmt.Errorf("open transcript: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	state.thread = name
	agent := AgentOf(root, name)
	session := strings.TrimSuffix(path.Base(name), ".jsonl")
	if agent != MainAgent {
		session = strings.Split(name, "/")[0]
	}
	reader := bufio.NewReader(file)
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(raw)) > 0 {
			state.add(raw, session, agent)
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("read transcript: %w", readErr)
		}
	}
}

func (state *reading) add(raw []byte, session, agent string) {
	var entry line
	if json.Unmarshal(raw, &entry) != nil {
		state.skipped++
		return
	}
	if entry.Type == "user" {
		state.addResults(entry)
		return
	}
	turn, id, ok := entry.turn(session, agent, state.since)
	if !ok {
		return
	}
	prior, seen := state.byMessage[id]
	if !seen || id == "" {
		turn.Thread = state.thread
		prior = len(state.turns)
		state.byMessage[id] = prior
		state.turns = append(state.turns, turn)
		state.register(prior, turn.uses)
		return
	}
	merged := &state.turns[prior]
	merged.Tokens = merged.Tokens.maxed(turn.Tokens)
	merged.CacheWrite1h = max(merged.CacheWrite1h, turn.CacheWrite1h)
	merged.Tools = append(merged.Tools, turn.Tools...)
	merged.Skills = append(merged.Skills, turn.Skills...)
	merged.Commands = append(merged.Commands, turn.Commands...)
	state.register(prior, turn.uses)
}

func (entry line) turn(session, agent string, since time.Time) (turn Turn, id string, ok bool) {
	if entry.Type != "assistant" {
		return Turn{}, "", false
	}
	stamp, parseErr := time.Parse(time.RFC3339, entry.Timestamp)
	var msg assistant
	if parseErr != nil || stamp.Before(since) || json.Unmarshal(entry.Message, &msg) != nil {
		return Turn{}, "", false
	}
	day := stamp.Local().Format(time.DateOnly)
	turn = Turn{
		Session: session, Agent: agent, Day: day, Model: msg.Model,
		CacheWrite1h: msg.Usage.Creation.Hour,
		Tokens: Tokens{
			Input: msg.Usage.Input, Output: msg.Usage.Output,
			CacheRead: msg.Usage.CacheRead, CacheWrite: msg.Usage.CacheWrite,
		},
	}
	for _, block := range msg.Content {
		if block.Type != "tool_use" {
			continue
		}
		turn.Tools = append(turn.Tools, block.Name)
		one := block.toUse()
		turn.uses = append(turn.uses, one)
		turn.Commands = append(turn.Commands, one.commands...)
		if skill := block.skillName(); skill != "" {
			turn.Skills = append(turn.Skills, skill)
		}
	}
	return turn, msg.ID, true
}
