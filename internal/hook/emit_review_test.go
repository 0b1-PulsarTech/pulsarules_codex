package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

type reviewCalls struct {
	mu    sync.Mutex
	dirs  []string
	files []string
}

func (calls *reviewCalls) record(dir, file string) {
	calls.mu.Lock()
	defer calls.mu.Unlock()
	calls.dirs = append(calls.dirs, dir)
	calls.files = append(calls.files, file)
}

func reviewDispatcher(
	t *testing.T, hooks hookcfg.Entry, reviews review.Set,
) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	root := t.TempDir()
	in := projectfacts.InputsFor(root, projectfacts.Env{})
	in.Config = &projectfile.File{Hooks: hooks}
	resolver := projectfacts.New(in)
	return dispatchCapture(Deps{
		ProjectDir: root, Reviews: reviews,
		Resolver: func() *projectfacts.Resolver { return resolver },
	})
}

func subagentStopPayload(t *testing.T, cwd string) []byte {
	t.Helper()
	return fmt.Appendf(nil, `{"session_id":%q,"cwd":%q}`, uniqueSessionID(t), cwd)
}

func heldSubagentStopPayload(t *testing.T, cwd string) []byte {
	t.Helper()
	return fmt.Appendf(nil, `{"session_id":%q,"cwd":%q,"stop_hook_active":true}`,
		uniqueSessionID(t), cwd)
}

type stopDecision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func TestDispatchSubagentStop(t *testing.T) {
	t.Parallel()

	errorsOnly := review.Findings{Text: "\nGovernance checks:\n  1 error\n", Errors: 1, Total: 1}
	warningsOnly := review.Findings{Text: "\nGovernance checks:\n  1 warning\n", Total: 1}
	testCases := []struct {
		name      string
		mode      hookcfg.Mode
		found     review.Findings
		held      bool
		wantBlock bool
		wantText  bool
	}{
		{name: "report mode adds context", found: errorsOnly, wantText: true},
		{name: "explicit report", mode: hookcfg.ModeReport, found: errorsOnly, wantText: true},
		{name: "deny blocks on errors", mode: hookcfg.ModeDeny, found: errorsOnly, wantBlock: true},
		{
			name: "deny reports warnings", mode: hookcfg.ModeDeny, found: warningsOnly,
			wantText: true,
		},
		{name: "off is silent", mode: hookcfg.ModeOff, found: errorsOnly},
		{name: "a held stop is silent", mode: hookcfg.ModeDeny, found: errorsOnly, held: true},
		{name: "clean is silent", mode: hookcfg.ModeDeny},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			entry := hookcfg.Entry{SubagentStop: hookcfg.SubagentStop{Mode: testCase.mode}}
			reviews := review.Set{
				Subagent: func(string, string) review.Findings { return testCase.found },
			}
			disp, out := reviewDispatcher(t, entry, reviews)
			payload := subagentStopPayload(t, "/work/acme/agent")
			if testCase.held {
				payload = heldSubagentStopPayload(t, "/work/acme/agent")
			}

			_ = disp.Dispatch("subagent-stop", payload)

			raw := strings.TrimSpace(out.String())
			if !testCase.wantBlock && !testCase.wantText {
				if raw != "" {
					t.Fatalf("output = %q, want silence", raw)
				}
				return
			}
			var decoded stopDecision
			if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
				t.Fatalf("unmarshal %q: %v", raw, err)
			}
			if gotBlock := decoded.Decision == "block"; gotBlock != testCase.wantBlock {
				t.Errorf("block = %v, want %v (%q)", gotBlock, testCase.wantBlock, raw)
			}
			if testCase.wantBlock && !strings.Contains(decoded.Reason, "1 error") {
				t.Errorf("reason = %q, want the findings", decoded.Reason)
			}
			if testCase.wantText && !strings.Contains(raw, "additionalContext") {
				t.Errorf("output = %q, want the findings as context", raw)
			}
		})
	}
}

func TestDispatchSubagentStop_WorkTree(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cwd     string
		wantDir string
	}{
		{name: "the payload cwd", cwd: "/work/acme/agent", wantDir: "/work/acme/agent"},
		{name: "no cwd falls back to the project dir"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			calls := &reviewCalls{}
			var project string
			disp, _ := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
				Subagent: func(dir, projectDir string) review.Findings {
					calls.record(dir, "")
					project = projectDir
					return review.Findings{}
				},
			})
			want := testCase.wantDir
			if want == "" {
				want = disp.projectDir
			}

			_ = disp.Dispatch("subagent-stop", subagentStopPayload(t, testCase.cwd))

			if len(calls.dirs) != 1 || calls.dirs[0] != want || project != disp.projectDir {
				t.Errorf("dirs = %v project = %q, want %q and %q",
					calls.dirs, project, want, disp.projectDir)
			}
		})
	}
}

func TestDispatchSubagentStop_Timeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		disp, out := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
			Subagent: func(string, string) review.Findings {
				<-release
				return review.Findings{Text: "late", Errors: 1, Total: 1}
			},
		})

		_ = disp.Dispatch("subagent-stop", subagentStopPayload(t, "/work/acme/agent"))

		if out.Len() != 0 {
			t.Errorf("output = %q, want silence after the budget", out.String())
		}
	})
}

func TestEvents_SubagentStopIsClaudeOnly(t *testing.T) {
	t.Parallel()

	for _, event := range Events() {
		if event.Host == "SubagentStop" {
			if !event.ClaudeOnly || event.Mode != "subagent-stop" || event.Timeout == 0 {
				t.Errorf("event = %+v, want a Claude-only subagent-stop with a timeout", event)
			}
			return
		}
	}
	t.Fatal("no SubagentStop event")
}
