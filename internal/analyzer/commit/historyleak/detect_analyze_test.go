package historyleak

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func detecting(params pass.ParamSet) *pass.Context {
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}}
}

func errorsOf(got []finding.Finding) []string {
	var texts []string
	for _, each := range got {
		if each.Severity == finding.SeverityError {
			texts = append(texts, each.File+" "+each.Message)
		}
	}
	return texts
}

func TestAnalyze_Detectors(t *testing.T) {
	t.Parallel()

	blob := func(path, content string) sourceStub {
		return sourceStub{
			blobs:    []vcs.AddedBlob{{Commit: "abcdef1234", Path: path, OID: "o1"}},
			contents: map[string]string{"o1": content},
		}
	}
	both := pass.ParamSet{ParamDetect: []string{"home-path", "ipv4"}}
	testCases := []struct {
		name   string
		params pass.ParamSet
		src    sourceStub
		want   []string
	}{
		{"off by default", nil, blob("a.md", "/home/jdoe/x 10.1.2.3\n"), nil},
		{
			"home path in a blob", both, blob("a.md", "ok\ncd /home/jdoe/x\n"),
			[]string{"a.md commit abcdef1 adds a home path"},
		},
		{
			"ipv4 in a blob", both, blob("a.md", "host 10.1.2.3\n"),
			[]string{"a.md commit abcdef1 adds an IPv4 address"},
		},
		{
			"only the named detector runs",
			pass.ParamSet{ParamDetect: []string{"ipv4"}},
			blob("a.md", "/home/jdoe/x\n"), nil,
		},
		{"allowed values pass", both, blob("a.md", "/home/user/x 127.0.0.1 192.0.2.4\n"), nil},
		{
			"fixture glob is exempt",
			pass.ParamSet{ParamDetect: []string{"ipv4"}, ParamDetectExempt: []string{"fx/**"}},
			blob("fx/a.txt", "10.1.2.3\n"), nil,
		},
		{
			"fixture glob does not spare other paths",
			pass.ParamSet{ParamDetect: []string{"ipv4"}, ParamDetectExempt: []string{"fx/**"}},
			blob("src/a.txt", "10.1.2.3\n"),
			[]string{"src/a.txt commit abcdef1 adds an IPv4 address"},
		},
		{
			"test file is not exempt by default", both, blob("x_test.go", "cd /home/jdoe/proj\n"),
			[]string{"x_test.go commit abcdef1 adds a home path"},
		},
		{"testdata is exempt by default", both, blob("a/testdata/x.txt", "/home/jdoe/x\n"), nil},
		{
			"commit message", both,
			sourceStub{messages: messages("deploy to 10.1.2.3")},
			[]string{" commit abcdef1 message names an IPv4 address"},
		},
		{
			"message is never exempt",
			pass.ParamSet{ParamDetect: []string{"ipv4"}, ParamDetectExempt: []string{"**"}},
			sourceStub{messages: messages("deploy to 10.1.2.3")},
			[]string{" commit abcdef1 message names an IPv4 address"},
		},
		{
			"unknown detector is a config error",
			pass.ParamSet{ParamDetect: []string{"mac"}},
			sourceStub{},
			[]string{" detect must name home-path or ipv4"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := errorsOf(NewAnalyzer(testCase.src, "a..b").Analyze(detecting(testCase.params)))
			if len(got) != len(testCase.want) {
				t.Fatalf("errors = %q, want %q", got, testCase.want)
			}
			for idx, want := range testCase.want {
				if !strings.Contains(got[idx], want) {
					t.Fatalf("error %d = %q, want containing %q", idx, got[idx], want)
				}
			}
		})
	}
}

func TestAnalyze_DetectorsNeverEchoTheMatch(t *testing.T) {
	t.Parallel()

	src := sourceStub{
		messages: messages("at 10.77.66.55"),
		blobs:    []vcs.AddedBlob{{Commit: "abcdef1234", Path: "n.txt", OID: "o1"}},
		contents: map[string]string{"o1": "10.77.66.55\n/home/zorblax/x\n"},
	}
	params := pass.ParamSet{ParamDetect: []string{"home-path", "ipv4"}}
	got := NewAnalyzer(src, "a..b").Analyze(detecting(params))
	if len(errorsOf(got)) != 3 {
		t.Fatalf("errors = %q, want 3", errorsOf(got))
	}
	for _, each := range got {
		all := strings.Join([]string{each.File, each.Message, each.Suggestion}, "|")
		if strings.Contains(all, "10.77") || strings.Contains(all, "zorblax") {
			t.Fatalf("finding echoes the match: %q", all)
		}
	}
}
