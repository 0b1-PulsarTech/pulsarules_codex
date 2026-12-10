package spend

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type message struct {
	id, day string
	tokens  Tokens
}

func assistantLine(msg message, blocks string) string {
	return `{"type":"assistant","timestamp":"` + msg.day + `T10:00:00Z","message":{"id":"` + msg.id +
		`","usage":{"input_tokens":` + strconv.FormatInt(
		msg.tokens.Input,
		10,
	) +
		`,"output_tokens":` + strconv.FormatInt(
		msg.tokens.Output,
		10,
	) +
		`,"cache_read_input_tokens":` + strconv.FormatInt(
		msg.tokens.CacheRead,
		10,
	) +
		`,"cache_creation_input_tokens":` + strconv.FormatInt(
		msg.tokens.CacheWrite,
		10,
	) +
		`},"content":[` + blocks + `]}}`
}

func writeFile(t *testing.T, path string, lines ...string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	toolBash := `{"type":"tool_use","name":"Bash","input":{"command":"SECRET"}}`
	toolSkill := `{"type":"tool_use","name":"Skill","input":{"skill":"go-style"}}`
	first := message{"m1", "2026-12-01", Tokens{1, 2, 3, 4}}
	writeFile(t, filepath.Join(dir, "s1.jsonl"),
		assistantLine(first, `{"type":"thinking"}`),
		assistantLine(first, toolBash),
		assistantLine(message{"m2", "2026-12-02", Tokens{2, 2, 2, 2}}, toolSkill+","+toolBash),
		`{"type":"user","timestamp":"2026-12-02T10:00:00Z","message":{"content":"hello"}}`,
		`{"type":"assistant","timestamp":"2026-12-02`,
	)
	writeFile(t, filepath.Join(dir, "s1", "subagents", "agent-a1.jsonl"),
		assistantLine(message{"m3", "2026-12-02", Tokens{5, 5, 5, 5}}, toolBash),
	)
	writeFile(t, filepath.Join(dir, "s1", "subagents", "agent-a1.meta.json"),
		`{"agentType":"fixer"}`,
	)
	return dir
}

func TestRead_CountsDedupesAndAttributes(t *testing.T) {
	t.Parallel()

	turns, _, err := Read(fixture(t), time.Time{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 3 {
		t.Fatalf("turns = %+v, want 3 (duplicate message id merged)", turns)
	}
	type turnKey struct {
		Session, Agent, Day string
		Tokens              Tokens
	}
	key := func(turn Turn) turnKey { return turnKey{turn.Session, turn.Agent, turn.Day, turn.Tokens} }
	want := turnKey{"s1", MainAgent, "2026-12-01", Tokens{1, 2, 3, 4}}
	if got := key(turns[0]); got != want || len(turns[0].Tools) != 1 {
		t.Errorf("first turn = %+v, want %+v with one tool", got, want)
	}
	if got := turns[2]; got.Agent != "fixer" || got.Session != "s1" {
		t.Errorf("subagent turn = %+v, want agent fixer in session s1", got)
	}
	if got := turns[1].Skills; len(got) != 1 || got[0] != "go-style" {
		t.Errorf("skills = %v, want [go-style]", got)
	}
}

func TestRead_SinceFiltersByDay(t *testing.T) {
	t.Parallel()

	turns, _, err := Read(fixture(t), time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 2 {
		t.Errorf("turns = %d, want 2 on or after 2026-12-02", len(turns))
	}
}

func TestRead_MissingDirFails(t *testing.T) {
	t.Parallel()

	if _, _, err := Read(filepath.Join(t.TempDir(), "absent"), time.Time{}); err == nil {
		t.Error("Read of a missing directory returned nil error")
	}
}

func TestRead_KeepsLargestStreamingUsage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	tool := `{"type":"tool_use","name":"Bash","input":{}}`
	writeFile(t, filepath.Join(dir, "s1.jsonl"),
		assistantLine(message{"m1", "2026-12-01", Tokens{1, 1, 5, 0}}, tool),
		assistantLine(message{"m1", "2026-12-01", Tokens{1, 50, 5, 0}}, tool),
		assistantLine(message{"m1", "2026-12-01", Tokens{1, 50, 5, 0}}, ""),
	)
	turns, _, err := Read(dir, time.Time{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 1 || turns[0].Tokens != (Tokens{1, 50, 5, 0}) || len(turns[0].Tools) != 2 {
		t.Errorf("turns = %+v, want one turn with output 50 and both tools", turns)
	}
}

func TestRead_SkipsBadLinesAndCountsThem(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "s1.jsonl"),
		assistantLine(message{"m1", "2026-12-01", Tokens{1, 1, 1, 1}}, ""),
		`{not json`,
		assistantLine(message{"m2", "2026-12-01", Tokens{2, 2, 2, 2}}, ""),
	)
	turns, skipped, err := Read(dir, time.Time{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 2 || skipped != 1 {
		t.Errorf("turns = %d, skipped = %d, want 2 and 1", len(turns), skipped)
	}
}

func TestRead_SinceComparesInstants(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	late := `{"type":"assistant","timestamp":"2026-12-01T23:30:00-03:00","message":{"id":"m1"}}`
	writeFile(t, filepath.Join(dir, "s1.jsonl"), late)
	since := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	turns, _, err := Read(dir, since)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 1 {
		t.Errorf("turns = %d, want the 02:30Z instant kept for a 00:00Z cutoff", len(turns))
	}
}

func TestRead_DedupesAcrossFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	same := assistantLine(message{"m1", "2026-12-01", Tokens{1, 2, 3, 4}}, "")
	writeFile(t, filepath.Join(dir, "a.jsonl"), same)
	writeFile(t, filepath.Join(dir, "b.jsonl"), same)
	turns, _, err := Read(dir, time.Time{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(turns) != 1 {
		t.Errorf("turns = %d, want 1 for a message id repeated across files", len(turns))
	}
}
