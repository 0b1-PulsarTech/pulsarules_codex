package compliance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func writeLines(t *testing.T, path string, lines ...string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func callLine(id, tool, input string) string {
	return `{"type":"assistant","timestamp":"2026-12-02T10:00:00Z","message":{"id":"m-` + id +
		`","content":[{"type":"tool_use","id":"` + id + `","name":"` + tool + `","input":` + input + `}]}}`
}

func cwdCallLine(id, tool, input, cwd string) string {
	return strings.Replace(callLine(id, tool, input), `{"type":"assistant",`,
		`{"type":"assistant","cwd":"`+cwd+`",`, 1)
}

func steerLine(id, text string) string {
	return `{"type":"attachment","timestamp":"2026-12-02T10:00:00Z","attachment":{` +
		`"type":"hook_additional_context","hookName":"PreToolUse:Bash","toolUseID":"` + id +
		`","content":["` + text + `"]}}`
}

func TestAnalyze_SteersAndWholeReads(t *testing.T) {
	t.Parallel()

	dir, state := t.TempDir(), t.TempDir()
	file := "/work/acme/big.go"
	sub := filepath.Join(dir, "s1", "subagents")
	writeLines(t, filepath.Join(sub, "agent-a1.jsonl"),
		callLine("t1", "Bash", `{"command":"grep -rn Foo ."}`),
		steerLine("t1", "prefer the gopls MCP: mcp__gopls__go_search"),
		callLine("t2", "mcp__gopls__go_search", `{}`),
		callLine("t3", "Read", `{"file_path":"`+file+`"}`),
		callLine("t4", "Read", `{"file_path":"`+file+`"}`),
		callLine("t5", "Grep", `{"path":"`+file+`"}`),
	)
	writeLines(t, filepath.Join(sub, "agent-a1.meta.json"), `{"agentType":"fixer"}`)
	log := eventlog.Log{Dir: state}
	if err := log.Append(
		"s1",
		"a1",
		eventlog.Event{Kind: "whole-read", Key: eventlog.Key(file)},
	); err != nil {
		t.Fatalf("Append: %v", err)
	}
	report, err := Analyze(dir, "acme", log, time.Time{})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	want := []Row{{Project: "acme", Agent: "fixer", Events: 2, Complied: 1, Ignored: 1}}
	if len(report.Rows) != 1 || report.Rows[0] != want[0] || report.Unmatched != 0 {
		t.Fatalf("report = %+v, want rows %+v", report, want)
	}
}

func TestAnalyze_StartGuidesJudgeTheFirstCalls(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	start := `{"type":"attachment","timestamp":"2026-12-02T10:00:00Z","attachment":{` +
		`"type":"hook_additional_context","hookName":"SubagentStart:fixer","content":["use mcp__gopls__go_search"]}}`
	sub := filepath.Join(dir, "s1", "subagents")
	writeLines(t, filepath.Join(sub, "agent-a1.jsonl"),
		start,
		callLine("t1", "Bash", `{"command":"ls"}`),
		callLine("t2", "Bash", `{"command":"rg Foo"}`),
		callLine("t3", "Edit", `{"file_path":"/x.go"}`),
	)
	writeLines(t, filepath.Join(sub, "agent-a1.meta.json"), `{"agentType":"fixer"}`)
	writeLines(
		t,
		filepath.Join(dir, "s1.jsonl"),
		strings.Replace(start, "SubagentStart:fixer", "SubagentStart:scout", 1),
	)
	report, err := Analyze(dir, "acme", eventlog.Log{Dir: t.TempDir()}, time.Time{})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	want := Row{Project: "acme", Agent: "fixer", IsGuide: true, Events: 1, Ignored: 1}
	if len(report.Rows) != 1 || report.Rows[0] != want {
		t.Fatalf("rows = %+v, want [%+v]", report.Rows, want)
	}
}

func guideLine(hook string) string {
	return `{"type":"attachment","timestamp":"2026-12-02T10:00:00Z","attachment":{` +
		`"type":"hook_additional_context","hookName":"` + hook +
		`","content":["use mcp__gopls__go_search"]}}`
}

func TestAnalyze_EachStartGuideJudgesItsOwnCalls(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeLines(t, filepath.Join(dir, "s1.jsonl"),
		guideLine("SessionStart:startup"),
		callLine("t1", "Bash", `{"command":"rg Foo"}`),
		callLine("t2", "Edit", `{"file_path":"/x.go"}`),
		callLine("t3", "Edit", `{"file_path":"/x.go"}`),
		callLine("t4", "Edit", `{"file_path":"/x.go"}`),
		guideLine("SessionStart:resume"),
		callLine("t5", "mcp__gopls__go_search", `{}`),
	)
	report, err := Analyze(dir, "acme", eventlog.Log{Dir: t.TempDir()}, time.Time{})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	want := Row{Project: "acme", Agent: "main", IsGuide: true, Events: 2, Complied: 1, Ignored: 1}
	if len(report.Rows) != 1 || report.Rows[0] != want {
		t.Fatalf("rows = %+v, want [%+v]", report.Rows, want)
	}
}

func TestAnalyze_WholeReadMatchesOnlyReadOrShellReadsInOrder(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	log := eventlog.Log{Dir: state}
	testCases := []struct {
		name          string
		keys          []string
		lines         []string
		wantUnmatched int
	}{
		{
			"an edit of the file is not a read",
			[]string{"/work/acme/big.go"},
			[]string{callLine("t1", "Edit", `{"file_path":"/work/acme/big.go"}`)},
			1,
		},
		{
			"a relative read resolves against the transcript cwd",
			[]string{"/work/acme/big.go"},
			[]string{cwdCallLine("t1", "Read", `{"file_path":"big.go"}`, "/work/acme")},
			0,
		},
		{
			"a shell read resolves against the transcript cwd",
			[]string{"/work/acme/big.go"},
			[]string{cwdCallLine("t1", "Bash", `{"command":"cat big.go"}`, "/work/acme")},
			0,
		},
		{
			"a grep of the file is not a read",
			[]string{"/work/acme/big.go"},
			[]string{callLine("t1", "Bash", `{"command":"grep -n x /work/acme/big.go | head"}`)},
			1,
		},
		{
			"events match the calls in their own order",
			[]string{"/work/acme/b.go", "/work/acme/a.go"},
			[]string{
				callLine("t1", "Read", `{"file_path":"/work/acme/a.go"}`),
				callLine("t2", "Read", `{"file_path":"/work/acme/b.go"}`),
			},
			1,
		},
	}
	for index, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, session := t.TempDir(), "s"+string(rune('a'+index))
			writeLines(t, filepath.Join(dir, session+".jsonl"), testCase.lines...)
			for _, key := range testCase.keys {
				event := eventlog.Event{Kind: "whole-read", Key: eventlog.Key(key)}
				if err := log.Append(session, "", event); err != nil {
					t.Fatalf("Append: %v", err)
				}
			}
			report, err := Analyze(dir, "acme", log, time.Time{})
			if err != nil {
				t.Fatalf("Analyze: %v", err)
			}
			if report.Unmatched != testCase.wantUnmatched {
				t.Fatalf("unmatched = %d, want %d", report.Unmatched, testCase.wantUnmatched)
			}
		})
	}
}

func TestAnalyze_WrappedGoplsCallComplies(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeLines(t, filepath.Join(dir, "s1.jsonl"),
		callLine("t1", "Bash", `{"command":"grep -rn Foo ."}`),
		steerLine("t1", "prefer the gopls MCP: mcp__gopls__go_search"),
		callLine("t2", "Bash", `{"command":"timeout 20 gopls references a.go:3:2"}`),
	)
	report, err := Analyze(dir, "acme", eventlog.Log{Dir: t.TempDir()}, time.Time{})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	want := Row{Project: "acme", Agent: "main", Events: 1, Complied: 1}
	if len(report.Rows) != 1 || report.Rows[0] != want {
		t.Fatalf("rows = %+v, want [%+v]", report.Rows, want)
	}
}

func TestWriteText_PutsStartGuidesInTheirOwnSection(t *testing.T) {
	t.Parallel()

	report := Report{Rows: []Row{
		{Project: "acme", Agent: "main", Events: 1, Complied: 1},
		{Project: "acme", Agent: "main", IsGuide: true, Events: 2, Ignored: 2},
	}}
	var out strings.Builder
	if err := WriteText(&out, report); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	text := out.String()
	steers, guides, found := strings.Cut(text, "start guides:")
	if !found || !strings.Contains(steers, "events=1 ") || strings.Contains(steers, "events=2 ") ||
		!strings.Contains(guides, "events=2 ") || strings.Contains(guides, "events=1 ") {
		t.Fatalf("sections are mixed:\n%s", text)
	}
}
