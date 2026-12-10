package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func wholeReadFiles() map[string]string {
	big := "package acme\n" + strings.Repeat("var _ = 1\n", 399)
	return map[string]string{
		"go.mod": "module acme\n\ngo 1.22\n", "big.go": big, "small.go": "package acme\n",
		".mcp.json": `{"mcpServers":{"nav":{"command":"gopls"}}}`,
		"notes.txt": strings.Repeat("line\n", 500),
	}
}

func withoutMCP(files map[string]string) map[string]string {
	delete(files, ".mcp.json")
	return files
}

func readInput(path string, extra string) string {
	encoded, _ := json.Marshal(path)
	return fmt.Sprintf(`{"file_path":%s%s}`, encoded, extra)
}

func TestWholeRead_Rows(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: wholeReadFiles()}
	testCases := []steerCase{
		{
			name:    "a Read with no limit is denied",
			fixture: fixture,
			tool:    "Read",
			want:    "deny",
			input:   readInput("big.go", ""),
			contains: []string{
				"400 lines",
				"sed -n 1,120p",
				"select:mcp__nav__go_file_context,mcp__nav__go_search",
			},
		},
		{
			name: "no wired gopls drops the MCP sentence", tool: "Read", want: "deny",
			fixture: steerFixture{files: withoutMCP(wholeReadFiles())},
			input:   readInput("big.go", ""), lacks: []string{"mcp__", "ToolSearch"},
		},
		{
			name: "cat is denied", fixture: fixture, tool: "Bash", want: "deny",
			input: bashInput("cat big.go"), contains: []string{"big.go has 400 lines"},
		},
		{
			name: "an unbounded sed is denied", fixture: fixture, tool: "Bash", want: "deny",
			input: bashInput("sed -n 1,500p big.go"), contains: []string{"400 lines"},
		},
		{
			name: "a bounded Read is silent", fixture: fixture, tool: "Read", want: "none",
			input: readInput("big.go", `,"offset":10,"limit":300`),
		},
		{
			name: "a bounded sed is silent", fixture: fixture, tool: "Bash", want: "none",
			input: bashInput("sed -n 10,40p big.go"),
		},
		{
			name: "cat piped on is silent", fixture: fixture, tool: "Bash", want: "none",
			input: bashInput("cat big.go | grep var"),
		},
		{
			name: "a short file is silent", fixture: fixture, tool: "Read", want: "none",
			input: readInput("small.go", ""),
		},
		{
			name: "a non-source file is silent", fixture: fixture, tool: "Read", want: "none",
			input: readInput("notes.txt", ""),
		},
		{
			name: "nudge mode only adds a note",
			tool: "Read",
			want: "context",
			fixture: steerFixture{files: wholeReadFiles(), hooks: hookcfg.Entry{
				WholeRead: hookcfg.WholeRead{Mode: hookcfg.ModeNudge},
			}},
			input: readInput(
				"big.go",
				"",
			),
			contains: []string{"Note: "},
			lacks:    []string{"Blocked"},
		},
		{
			name: "off is silent", tool: "Read", want: "none",
			fixture: steerFixture{files: wholeReadFiles(), hooks: hookcfg.Entry{
				WholeRead: hookcfg.WholeRead{Mode: hookcfg.ModeOff},
			}},
			input: readInput("big.go", ""),
		},
		{
			name: "a raised threshold lets it through", tool: "Read", want: "none",
			fixture: steerFixture{files: wholeReadFiles(), hooks: hookcfg.Entry{
				WholeRead: hookcfg.WholeRead{Lines: new(500)},
			}},
			input: readInput("big.go", ""),
		},
	}
	runWholeReadCases(t, testCases)
}

func runWholeReadCases(t *testing.T, testCases []steerCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := testCase.fixture.dispatcher(t)
			input := strings.Replace(
				testCase.input,
				"big.go",
				filepath.Join(disp.projectDir, "big.go"),
				1,
			)
			input = strings.ReplaceAll(
				input,
				"small.go",
				filepath.Join(disp.projectDir, "small.go"),
			)
			input = strings.ReplaceAll(
				input,
				"notes.txt",
				filepath.Join(disp.projectDir, "notes.txt"),
			)
			_ = disp.Dispatch(
				"pre-search",
				steerPayload(uniqueSessionID(t), "", testCase.tool, input),
			)
			assertSteer(t, testCase, strings.ReplaceAll(out.String(), disp.projectDir+"/", ""))
		})
	}
}

func TestWholeRead_DenyRepeats(t *testing.T) {
	t.Parallel()

	disp, out := steerFixture{files: wholeReadFiles()}.dispatcher(t)
	session := uniqueSessionID(t)
	input := readInput(filepath.Join(disp.projectDir, "big.go"), "")
	steps := []struct {
		name  string
		agent string
		want  string
	}{
		{"first read is denied", "", "deny"},
		{"the repeat is denied again", "", "deny"},
		{"another agent is denied too", "agent-2", "deny"},
	}
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch("pre-search", steerPayload(session, step.agent, "Read", input))
		assertSteer(t, steerCase{name: step.name, want: step.want}, out.String())
	}
	log := eventlog.Log{Dir: disp.skillGate().Store.Dir}
	t.Cleanup(func() {
		_ = os.Remove(log.Path(session, ""))
		_ = os.Remove(log.Path(session, "agent-2"))
	})
	want := eventlog.Event{
		Kind: eventlog.KindWholeRead, Language: "go", Lines: 400, Reason: "deny", Tool: "Read",
		Key: eventlog.Key(filepath.Join(disp.projectDir, "big.go")),
	}
	if events := log.Read(session, ""); !slices.Equal(events, []eventlog.Event{want, want}) {
		t.Fatalf("main events = %+v, want two %+v", events, want)
	}
	if events := log.Read(session, "agent-2"); !slices.Equal(events, []eventlog.Event{want}) {
		t.Fatalf("agent-2 events = %+v, want one %+v", events, want)
	}
}

func TestWholeRead_NudgeOncePerFilePerAgent(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: wholeReadFiles(), hooks: hookcfg.Entry{
		WholeRead: hookcfg.WholeRead{Mode: hookcfg.ModeNudge},
	}}
	disp, out := fixture.dispatcher(t)
	session := uniqueSessionID(t)
	input := readInput(filepath.Join(disp.projectDir, "big.go"), "")
	steps := []struct {
		name  string
		agent string
		want  string
	}{
		{"first read is noted", "", "context"},
		{"the repeat is silent", "", "none"},
		{"another agent is noted once", "agent-2", "context"},
		{"and then silent", "agent-2", "none"},
	}
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch("pre-search", steerPayload(session, step.agent, "Read", input))
		assertSteer(t, steerCase{name: step.name, want: step.want}, out.String())
	}
}

func TestWholeRead_SessionID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		session string
	}{
		{name: "an empty id", session: ""},
		{name: "a path-like id", session: "../../../escape-probe"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, _ := steerFixture{files: wholeReadFiles()}.dispatcher(t)
			input := readInput(filepath.Join(disp.projectDir, "big.go"), "")
			_ = disp.Dispatch("pre-search", steerPayload(testCase.session, "", "Read", input))
			dir := disp.skillGate().Store.Dir
			log := eventlog.Log{Dir: dir}
			id := newSessionTracker(testCase.session).SessionID()
			t.Cleanup(func() { _ = os.Remove(log.Path(id, "")) })
			key := eventlog.Key(filepath.Join(disp.projectDir, "big.go"))
			got := slices.DeleteFunc(log.Read(id, ""), func(event eventlog.Event) bool {
				return event.Key != key
			})
			if len(got) != 1 {
				t.Fatalf("events under the tracker id = %+v, want one", got)
			}
			outside := filepath.Join(dir, "..", "..", "escape-probe")
			if _, err := os.Stat(outside); err == nil {
				t.Fatalf("event written outside the log dir: %s", outside)
			}
		})
	}
}
