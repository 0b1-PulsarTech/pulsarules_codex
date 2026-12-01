package hook

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func editedPayload(t *testing.T, tool, cwd, file string) []byte {
	t.Helper()
	return fmt.Appendf(nil,
		`{"session_id":%q,"cwd":%q,"tool_name":%q,"tool_input":{"file_path":%q}}`,
		uniqueSessionID(t), cwd, tool, file)
}

func TestDispatchPostEdit_FileAnalysis(t *testing.T) {
	t.Parallel()

	found := review.Findings{Text: "acme.go: not gofmt-formatted\n", Total: 1}
	testCases := []struct {
		name     string
		mode     hookcfg.Mode
		found    review.Findings
		tool     string
		wantText bool
	}{
		{name: "findings come back as context", found: found, tool: "Edit", wantText: true},
		{name: "a write is checked too", found: found, tool: "Write", wantText: true},
		{name: "clean is silent", tool: "Edit"},
		{name: "off is silent", mode: hookcfg.ModeOff, found: found, tool: "Edit"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			entry := hookcfg.Entry{PostEdit: hookcfg.PostEdit{Mode: testCase.mode}}
			reviews := review.Set{
				File: func(string, string) review.Findings { return testCase.found },
			}
			disp, out := reviewDispatcher(t, entry, reviews)

			_ = disp.Dispatch("post-edit",
				editedPayload(t, testCase.tool, "/work/acme", "/work/acme/pkg/acme.go"))

			got := strings.Contains(out.String(), "not gofmt-formatted")
			if got != testCase.wantText {
				t.Errorf("output = %q, want findings = %v", out.String(), testCase.wantText)
			}
		})
	}
}

func TestDispatchPostEdit_FileAnalysisPaths(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		cwd      string
		file     string
		wantDir  string
		wantFile string
	}{
		{
			name: "absolute path", cwd: "/work/acme", file: "/opt/acme/wt/pkg/a.go",
			wantDir: "/opt/acme/wt/pkg", wantFile: "/opt/acme/wt/pkg/a.go",
		},
		{
			name: "relative path joins the cwd", cwd: "/work/acme", file: "pkg/a.go",
			wantDir: "/work/acme/pkg", wantFile: "/work/acme/pkg/a.go",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			calls := &reviewCalls{}
			disp, _ := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
				File: func(dir, file string) review.Findings {
					calls.record(dir, file)
					return review.Findings{}
				},
			})

			_ = disp.Dispatch("post-edit", editedPayload(t, "Edit", testCase.cwd, testCase.file))

			if len(calls.dirs) != 1 || calls.dirs[0] != testCase.wantDir ||
				calls.files[0] != testCase.wantFile {
				t.Errorf("dirs = %v files = %v, want %q %q",
					calls.dirs, calls.files, testCase.wantDir, testCase.wantFile)
			}
		})
	}
}

func TestDispatchPostEdit_FileAnalysisTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		disp, out := reviewDispatcher(t, hookcfg.Entry{}, review.Set{
			File: func(string, string) review.Findings {
				<-release
				return review.Findings{Text: "late", Total: 1}
			},
		})

		_ = disp.Dispatch("post-edit", editedPayload(t, "Edit", "/work/acme", "/work/acme/a.go"))

		if out.Len() != 0 {
			t.Errorf("output = %q, want silence after the budget", out.String())
		}
	})
}
