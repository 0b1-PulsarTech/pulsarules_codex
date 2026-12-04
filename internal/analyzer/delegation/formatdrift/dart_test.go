package formatdrift

import (
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func dartCases() []analyzeCase {
	both := pass.ParamSet{ParamFormatters: []string{"gofumpt", "dart"}}
	return []analyzeCase{
		{
			name:         "misformatted dart file is an error",
			files:        map[string]string{"lib/a.dart": "BAD\n", "lib/b.dart": "fine\n"},
			params:       pass.ParamSet{ParamFormatters: []string{"dart"}},
			wantFiles:    []string{"lib/a.dart"},
			wantSeverity: finding.SeverityError,
		},
		{
			name:         "each formatter judges only its own language",
			files:        map[string]string{"a.go": "BAD\n", "b.dart": "BAD\n"},
			params:       both,
			wantFiles:    []string{"a.go", "b.dart"},
			wantSeverity: finding.SeverityError,
		},
		{
			name:   "dart formatter is idle when only go files changed",
			files:  map[string]string{"a.go": "fine\n"},
			params: pass.ParamSet{ParamFormatters: []string{"dart"}},
		},
		{
			name:   "go formatter is idle when only dart files changed",
			files:  map[string]string{"a.dart": "BAD\n"},
			params: pass.ParamSet{ParamFormatters: []string{"gofumpt"}},
		},
	}
}

func TestRealDartFormat(t *testing.T) {
	t.Parallel()

	if realDart == "" {
		t.Skip("dart is not on PATH")
	}
	argv, isKnown := formatterArgv("dart", 100)
	if !isKnown {
		t.Fatal("dart is not a known formatter")
	}
	testCases := []struct {
		name      string
		content   string
		wantDrift bool
	}{
		{name: "misformatted", content: "void main( ){print( \"x\" );}\n", wantDrift: true},
		{name: "formatted", content: "void main() {\n  print(\"x\");\n}\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			work := job{
				path: "lib/a.dart", rel: "lib/a.dart", dir: t.TempDir(),
				content: []byte(testCase.content),
			}
			command := append([]string{realDart}, argv[1:]...)
			got := checkFile(work, [][]string{command}, time.Minute)
			if (len(got) == 1) != testCase.wantDrift || len(got) > 1 {
				t.Fatalf("got %v, want drift %v", got, testCase.wantDrift)
			}
		})
	}
}
