package hook

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func TestNewHookDispatcher_WiresTheReviews(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		mode    string
		payload func(dir string) string
	}{
		{
			name: "subagent-stop", mode: "subagent-stop",
			payload: func(dir string) string {
				return fmt.Sprintf(`{"session_id":"wire-sub-%d","cwd":%q}`, len(dir), dir)
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			initGitRepo(t, dir)
			writeHookFile(t, dir, "hand.go", "package demo\n\n// a "+dash+" b\n")
			var out bytes.Buffer
			disp := newHookDispatcher(hook.Deps{
				Templates: templates.Set{}, ProjectDir: dir, Out: &out,
			}, func() (*emoji.Catalog, error) { return testEmojiCatalog(t), nil }, testLoader())

			_ = disp.Dispatch(testCase.mode, []byte(testCase.payload(dir)))

			if !strings.Contains(out.String(), "hand.go") {
				t.Errorf("output = %q, want the finding on hand.go", out.String())
			}
		})
	}
}
