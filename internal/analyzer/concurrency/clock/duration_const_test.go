package clock

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestGoDurationConstants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		source   string
		want     []string
		contains []string
	}{
		{
			name: "a const duration is weighed",
			source: "package foo\nimport \"time\"\n" +
				"const pollEvery = 5 * time.Second\nfunc f() {\n\ttime.Sleep(pollEvery)\n}\n",
			want:     []string{"foo.go:5 warning"},
			contains: []string{"5.0 s"},
		},
		{
			name: "a const block entry is weighed",
			source: "package foo\nimport \"time\"\n" +
				"const (\n\tgrace = 3 * time.Second\n)\nfunc f() {\n\ttime.Sleep(grace)\n}\n",
			want:     []string{"foo.go:7 warning"},
			contains: []string{"3.0 s"},
		},
		{
			name: "a wrapper call weighs the const it passes",
			source: "package foo\nimport \"time\"\nconst settle = 2 * time.Second\n" +
				"func nap(d time.Duration) { time.Sleep(d) }\n" +
				"func f() {\n\tnap(settle)\n\tnap(settle)\n}\n",
			want:     []string{"foo.go:4 warning"},
			contains: []string{"2 calls", "4.0 s"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := analyzeSource(t, testCase.source)
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
			for _, part := range testCase.contains {
				if text := costText(hits); !strings.Contains(text, part) {
					t.Fatalf("output lacks %q:\n%s", part, text)
				}
			}
		})
	}
}

func TestDartDurationConstants(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "a const duration is weighed",
			files: map[string]string{"lib/a.dart": "const _grace = Duration(seconds: 4);\n" +
				"Future<void> f() async {\n  await Future<void>.delayed(_grace);\n}\n"},
			want:     []string{"lib/a.dart:3 warning"},
			contains: []string{"4.0 s"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := NewAnalyzer().Analyze(dartfixture.Context(t, testCase.files))
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
			if text := costText(hits); !strings.Contains(text, testCase.contains[0]) {
				t.Fatalf("output lacks %q:\n%s", testCase.contains[0], text)
			}
		})
	}
}
