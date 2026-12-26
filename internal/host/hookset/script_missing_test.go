package hookset

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestScript_MissingBinary(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	const notice = "The pulsarules binary is missing, so none of its agent hooks run in this session. " +
		"Tell the user, and run pulsarules_cli install again to restore it."
	testCases := []struct {
		name    string
		mode    string
		dialect string
		want    string
	}{
		{
			name: "session start says so", mode: "session-start",
			want: `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"` +
				notice + `"}}` + "\n",
		},
		{
			name: "antigravity reads its own shape", mode: "session-start", dialect: "antigravity",
			want: `{"injectSteps":[{"systemMessage":{"systemMessage":"` + notice + `"}}]}` + "\n",
		},
		{name: "an edit stays silent", mode: "post-edit"},
		{name: "a stop stays silent", mode: "stop"},
	}
	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			values := testValues()
			values.Bin = ShellQuote(filepath.Join(dir, "absent"))
			if _, installErr := Install(templates, dir, values); installErr != nil {
				t.Fatalf("Install: %v", installErr)
			}
			script := filepath.Join(dir, HooksSubdir, ScriptName)
			cmd := exec.CommandContext(t.Context(), "bash", script, testCase.mode)
			cmd.Env = []string{"PULSARULES_HOOK_DIALECT=" + testCase.dialect}
			got, runErr := cmd.Output()
			if runErr != nil {
				t.Fatalf("run script: %v", runErr)
			}
			if string(got) != testCase.want {
				t.Errorf("output = %q, want %q", got, testCase.want)
			}
		})
	}
}
