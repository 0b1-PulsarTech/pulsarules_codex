package spend

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func useLine(id, day, model, uses string) string {
	return `{"type":"assistant","timestamp":"` + day + `T10:00:00Z","message":{"id":"` + id +
		`","model":"` + model + `","usage":{"input_tokens":1},"content":[` + uses + `]}}`
}

func bashUse(id, command string) string {
	return `{"type":"tool_use","id":"` + id + `","name":"Bash","input":{"command":"` + command + `"}}`
}

func resultLine(id, content string) string {
	return `{"type":"user","timestamp":"2026-12-02T10:01:00Z","message":{"content":[` +
		`{"type":"tool_result","tool_use_id":"` + id + `","content":` + content + `}]}}`
}

func resultsFixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "s1.jsonl"),
		useLine("m1", "2026-12-02", "claude-opus-5-5",
			bashUse("t1", "FOO=1 grep -rn x . | head; /usr/bin/sed -n 1p f")),
		resultLine("t1", `"abcde"`),
		useLine("m2", "2026-12-02", "claude-opus-5-5",
			`{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"f"}}`),
		resultLine("t2", `[{"type":"text","text":"xy"},{"type":"text","text":"zzz"}]`),
		resultLine("unknown", `"ignored"`),
		useLine("m0", "2026-11-01", "claude-opus-5-5", bashUse("told", "cat f")),
		resultLine("told", `"too old"`),
	)
	writeFile(t, filepath.Join(dir, "s1", "subagents", "agent-a1.jsonl"),
		useLine("m3", "2026-12-02", "claude-sonnet-5-5", bashUse("t3", "cat a")),
		resultLine("t3", `"0123456789"`),
	)
	writeFile(t, filepath.Join(dir, "s1", "subagents", "agent-a1.meta.json"),
		`{"agentType":"fixer"}`,
	)
	return dir
}

func TestRead_PairsResultsWithToolUses(t *testing.T) {
	t.Parallel()

	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	turns, _, err := Read(resultsFixture(t), since)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	got := map[string][]ToolResult{}
	for _, turn := range turns {
		got[turn.Agent+"/"+turn.Model] = append(got[turn.Agent+"/"+turn.Model], turn.Results...)
	}
	want := map[string][]ToolResult{
		"main/claude-opus-5-5": {
			{Tool: "Bash", Commands: []string{"head", "sed"}, Bytes: 5},
			{Tool: "Read", Bytes: 5},
		},
		"fixer/claude-sonnet-5-5": {{Tool: "Bash", Commands: []string{"cat"}, Bytes: 10}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("results = %+v, want %+v", got, want)
	}
}

func TestGroup_ResultBytes(t *testing.T) {
	t.Parallel()

	turns, _, err := Read(resultsFixture(t), time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	testCases := []struct {
		name string
		by   Dimension
		want map[string]int64
	}{
		{"tool", ByTool, map[string]int64{"Bash": 15, "Read": 5}},
		{
			"command",
			ByCommand,
			map[string]int64{"grep": 0, "head": 3, "sed": 2, "cat": 10, noCommand: 0},
		},
		{"agent", ByAgent, map[string]int64{MainAgent: 10, "fixer": 10}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := map[string]int64{}
			for _, row := range Group(turns, testCase.by, 1).Rows {
				got[row.Key] = row.ResultBytes
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("bytes = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRead_CommandsSkipKeywordsBuiltinsAndWrappers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		all     []string
		outputs []string
	}{
		{"loop keywords", "for f in a b; do cat $f; done", []string{"cat"}, []string{"cat"}},
		{
			"conditional",
			"if test -f a; then cat a; fi",
			[]string{"test", "cat"},
			[]string{"test", "cat"},
		},
		{"subshell", "(cd /x && go test ./...)", []string{"go"}, []string{"go"}},
		{"silent builtins", "cd x && export A=1; set -e; ls", []string{"ls"}, []string{"ls"}},
		{
			"wrappers",
			"timeout 5 env B=2 rtk grep x f; systemd-run --user --scope -q -p MemoryMax=6G go test",
			[]string{"grep", "go"},
			[]string{"grep", "go"},
		},
		{"xargs and nice", "ls | xargs -n1 nice -n 5 wc", []string{"ls", "wc"}, []string{"wc"}},
		{
			"pipeline last stage",
			"grep x f | sort | head",
			[]string{"grep", "sort", "head"},
			[]string{"head"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "s1.jsonl"),
				useLine("m1", "2026-12-02", "claude-opus-5-5", bashUse("t1", testCase.command)),
				resultLine("t1", `"abc"`),
			)
			turns, _, err := Read(dir, time.Time{})
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if !reflect.DeepEqual(turns[0].Commands, testCase.all) {
				t.Errorf("commands = %v, want %v", turns[0].Commands, testCase.all)
			}
			if got := turns[0].Results[0].Commands; !reflect.DeepEqual(got, testCase.outputs) {
				t.Errorf("result commands = %v, want %v", got, testCase.outputs)
			}
		})
	}
}

func TestGroup_ShellResultWithNoCommandKeepsItsBytes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "s1.jsonl"),
		useLine("m1", "2026-12-02", "claude-opus-5-5", bashUse("t1", "cd /nowhere")),
		resultLine("t1", `"no such directory"`),
	)
	turns, _, err := Read(dir, time.Time{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	var got int64
	for _, row := range Group(turns, ByCommand, 1).Rows {
		if row.Key == noCommand {
			got = row.ResultBytes
		}
	}
	if want := int64(len("no such directory")); got != want {
		t.Fatalf("bytes under %q = %d, want %d", noCommand, got, want)
	}
}
