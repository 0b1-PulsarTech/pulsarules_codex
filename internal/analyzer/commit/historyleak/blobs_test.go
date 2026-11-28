package historyleak

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func TestAnalyze_GitFailureNeverEchoesGitOutput(t *testing.T) {
	t.Parallel()

	const term = "zorblax"
	fatal := errors.New("fatal: no upstream configured for branch 'feat/zorblax-y'")
	testCases := []struct {
		name string
		src  sourceStub
	}{
		{"range messages", sourceStub{msgErr: fatal}},
		{"added blobs", sourceStub{blobErr: fatal}},
		{"blob stream", sourceStub{
			blobs:     []vcs.AddedBlob{{Commit: "abcdef1234", Path: "n.txt", OID: "o1"}},
			streamErr: fatal,
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.src, "@{u}..HEAD").Analyze(configured([]string{term}))
			if len(got) == 0 {
				t.Fatal("findings = none, want the failure reported")
			}
			for _, each := range got {
				all := strings.Join([]string{each.File, each.Message, each.Suggestion}, "|")
				if strings.Contains(strings.ToLower(all), term) || strings.Contains(all, "fatal") {
					t.Fatalf("finding echoes git output: %q", all)
				}
			}
		})
	}
}
