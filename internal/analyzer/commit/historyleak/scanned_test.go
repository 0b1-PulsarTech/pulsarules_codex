package historyleak

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func scannedNotes(got []finding.Finding) []string {
	var notes []string
	for _, each := range got {
		if each.Severity == finding.SeverityInfo && strings.HasPrefix(each.Message, "scanned ") {
			notes = append(notes, each.Message)
		}
	}
	return notes
}

func TestAnalyze_ReportsScannedCount(t *testing.T) {
	t.Parallel()

	oneBlob := []vcs.AddedBlob{{Commit: "abcdef1234", Path: "n.txt", OID: "o1"}}
	testCases := []struct {
		name string
		src  sourceStub
		want []string
	}{
		{
			"lines and messages",
			sourceStub{
				messages: messages("one", "two"), blobs: oneBlob,
				contents: map[string]string{"o1": "a\nb\nc\n"},
			},
			[]string{"scanned 3 added lines and 2 commit messages"},
		},
		{
			"an empty range scans nothing",
			sourceStub{},
			[]string{"scanned 0 added lines and 0 commit messages"},
		},
		{
			"an unreadable range reports no count",
			sourceStub{msgErr: errGit},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.src, "a..b").Analyze(configured([]string{"acme"}))
			notes := scannedNotes(got)
			if strings.Join(notes, "|") != strings.Join(testCase.want, "|") {
				t.Fatalf("notes = %q, want %q", notes, testCase.want)
			}
		})
	}
}

func TestAnalyze_RequireScannedFailsOnAZeroScan(t *testing.T) {
	t.Parallel()

	oneBlob := []vcs.AddedBlob{{Commit: "abcdef1234", Path: "n.txt", OID: "o1"}}
	testCases := []struct {
		name    string
		require any
		src     sourceStub
		want    []string
	}{
		{
			"zero lines over commits", true,
			sourceStub{messages: messages("one")},
			[]string{" scanned 0 added lines over 1 commits"},
		},
		{"not required", false, sourceStub{messages: messages("one")}, nil},
		{"an empty range is fine", true, sourceStub{}, nil},
		{
			"lines scanned", true,
			sourceStub{
				messages: messages("one"), blobs: oneBlob,
				contents: map[string]string{"o1": "a\n"},
			},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			params := pass.ParamSet{
				ParamPrivateTerms: []string{"acme"}, ParamRequireScanned: testCase.require,
			}
			got := errorsOf(NewAnalyzer(testCase.src, "a..b").Analyze(detecting(params)))
			if strings.Join(got, "|") != strings.Join(testCase.want, "|") {
				t.Fatalf("errors = %q, want %q", got, testCase.want)
			}
		})
	}
}
