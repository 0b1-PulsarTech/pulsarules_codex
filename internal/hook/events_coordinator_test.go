package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/profile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type coordinatorStep struct {
	mode    string
	payload string
}

func coordinatorDispatcher(t *testing.T, mcp string) (*Dispatcher, func() string, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "acme-coordinator")
	if err := os.MkdirAll(root, 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"go.mod": "module acme\n", ".mcp.json": mcp}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	disp, out := dispatchCapture(Deps{
		ProjectDir: root, Templates: templates.New(assets),
		MCPConfig: filepath.Join(root, ".mcp.json"), TrackerServer: "acme",
		Profile: profile.Coordinator,
	})
	read := func() string {
		text := out.String()
		out.Reset()
		return text
	}
	return disp, read, uniqueSessionID(t)
}

func bashStep(command string) coordinatorStep {
	return coordinatorStep{
		mode: "pre-search",
		payload: fmt.Sprintf(
			`{"session_id":%%q,"tool_name":"Bash","tool_input":{"command":%q}}`,
			command,
		),
	}
}

func toolStep(tool, input string) coordinatorStep {
	return coordinatorStep{
		mode:    ModePostTracker,
		payload: `{"session_id":%q,"tool_name":"` + tool + `","tool_input":` + input + `}`,
	}
}

type coordinatorCase struct {
	name  string
	steps []coordinatorStep
	want  string
	avoid string
}

const (
	familyMCP       = `{"mcpServers":{"acme-ops":{},"nav":{"command":"gopls"}}}`
	ownerAskCommand = "orca bot item set 3 --status needs-you --comment c --ask 'Merge now?'"
)

func stopStep() coordinatorStep {
	return coordinatorStep{mode: "stop", payload: `{"session_id":%q}`}
}

func resetStep() coordinatorStep {
	return coordinatorStep{mode: "user-prompt", payload: `{"session_id":%q,"prompt":"go"}`}
}

func askStep() coordinatorStep {
	return coordinatorStep{
		mode:    "pre-ask",
		payload: `{"session_id":%q,"tool_name":"AskUserQuestion","tool_input":{}}`,
	}
}

func briefStep() coordinatorStep { return toolStep("mcp__acme-ops__get_briefing", `{}`) }

func runCoordinatorCase(t *testing.T, mcp string, testCase coordinatorCase) {
	t.Helper()
	disp, read, id := coordinatorDispatcher(t, mcp)
	var last string
	for _, step := range testCase.steps {
		_ = disp.Dispatch(step.mode, fmt.Appendf(nil, step.payload, id))
		last = read()
	}
	if testCase.want == "" && last != "" {
		t.Fatalf("want silence, got:\n%s", last)
	}
	if !strings.Contains(last, testCase.want) {
		t.Errorf("last output lacks %q:\n%s", testCase.want, last)
	}
	if testCase.avoid != "" && strings.Contains(last, testCase.avoid) {
		t.Errorf("last output holds %q:\n%s", testCase.avoid, last)
	}
}

func TestDispatcher_CoordinatorProfile(t *testing.T) {
	t.Parallel()

	const (
		decisionLine = "kind=decision before you end the turn"
		ownerReply   = "orca bot item comment 3 --comment 'done, see the PR'"
	)
	recorded := toolStep("mcp__acme-ops__add_comment", `{"kind":"decision"}`)
	comment := toolStep("mcp__acme-ops__add_comment", `{"kind":"comment"}`)
	testCases := []coordinatorCase{
		{
			"a tracker read reminds the decision",
			[]coordinatorStep{resetStep(), briefStep(), stopStep()},
			decisionLine,
			"",
		},
		{
			"an owner reply reminds the decision",
			[]coordinatorStep{resetStep(), bashStep(ownerReply), stopStep()},
			decisionLine,
			"",
		},
		{
			"an owner ask reminds the decision",
			[]coordinatorStep{resetStep(), bashStep(ownerAskCommand), stopStep()},
			decisionLine,
			"",
		},
		{
			"a plain comment still reminds",
			[]coordinatorStep{resetStep(), comment, stopStep()},
			decisionLine,
			"",
		},
		{
			"a recorded decision silences the stop",
			[]coordinatorStep{resetStep(), briefStep(), recorded, stopStep()},
			"",
			"",
		},
		{"an untouched turn stays silent", []coordinatorStep{resetStep(), stopStep()}, "", ""},
		{
			"the reminder fires once per turn",
			[]coordinatorStep{resetStep(), briefStep(), stopStep(), stopStep()},
			"",
			"",
		},
		{
			"a new turn reminds again",
			[]coordinatorStep{
				resetStep(),
				briefStep(),
				stopStep(),
				resetStep(),
				briefStep(),
				stopStep(),
			},
			decisionLine,
			"",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runCoordinatorCase(t, familyMCP, testCase)
		})
	}
}

func TestDispatcher_CoordinatorQuietRows(t *testing.T) {
	t.Parallel()

	write := coordinatorStep{
		mode:    "pre-edit",
		payload: `{"session_id":%q,"tool_name":"Write","tool_input":{"file_path":"main.go"}}`,
	}
	start := coordinatorStep{mode: "session-start", payload: `{"session_id":%q}`}
	testCases := []coordinatorCase{
		{
			"an orca ask in bash gets the ask reminder",
			[]coordinatorStep{bashStep(ownerAskCommand)},
			"search the tracker for decisions (kind=decision)",
			"",
		},
		{"a plain bash command stays silent", []coordinatorStep{bashStep("ls -la")}, "", ""},
		{
			"an ask after a bash ask stays silent",
			[]coordinatorStep{bashStep(ownerAskCommand), askStep()},
			"",
			"",
		},
		{
			"a bash ask after an ask stays silent",
			[]coordinatorStep{askStep(), bashStep(ownerAskCommand)},
			"",
			"",
		},
		{"an edit gets no reminder", []coordinatorStep{write}, "", ""},
		{
			"the session start skips the contract",
			[]coordinatorStep{start},
			"get_briefing",
			"project-router",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runCoordinatorCase(t, familyMCP, testCase)
		})
	}
}

func TestDispatcher_CoordinatorTrackerFamily(t *testing.T) {
	t.Parallel()

	const anyProject = "get_briefing(since='last'), then"
	testCases := []struct {
		mcp      string
		scenario coordinatorCase
	}{
		{
			familyMCP,
			coordinatorCase{
				"the sync names the family project",
				[]coordinatorStep{resetStep()},
				"for project ops",
				"",
			},
		},
		{
			`{"mcpServers":{}}`,
			coordinatorCase{
				"no tracker server means silence",
				[]coordinatorStep{resetStep(), briefStep(), stopStep()},
				"",
				"",
			},
		},
		{
			`{"mcpServers":{"acme":{}}}`,
			coordinatorCase{
				"a bare base server names no project",
				[]coordinatorStep{resetStep()},
				anyProject,
				"for project",
			},
		},
		{
			`{"mcpServers":{"acme-ops":{},"acme-web":{}}}`,
			coordinatorCase{
				"two family servers name no project",
				[]coordinatorStep{resetStep()},
				anyProject,
				"for project",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.scenario.name, func(t *testing.T) {
			t.Parallel()
			runCoordinatorCase(t, testCase.mcp, testCase.scenario)
		})
	}
}
