package overlap

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func own(id, file string, line int) finding.Finding {
	message := "Busy has cyclomatic complexity 22, max 15"
	return finding.Finding{AnalyzerID: id, File: file, Line: line, Message: message}
}

func louder(hit finding.Finding) finding.Finding {
	hit.Severity = finding.SeverityError
	return hit
}

func delegated(id, tool, file string, line int) finding.Finding {
	return finding.Finding{AnalyzerID: id, Tool: tool, File: file, Line: line, Message: "ext"}
}

func lengthOnlyRows() []finding.Finding {
	return []finding.Finding{
		delegated("golangci-lint/gocyclo", "golangci-lint", "a.go", 3),
		{AnalyzerID: "complexity", File: "a.go", Line: 3, Message: "Busy is 96 lines, max 80"},
	}
}

func loudRows() []finding.Finding {
	return []finding.Finding{
		louder(delegated("biome-lint/noconsole", "biome-lint", "a.ts", 2)),
		own("stray-output", "a.ts", 2),
	}
}

func apartRows() []finding.Finding {
	return []finding.Finding{
		delegated("ruff/c901", "ruff", "a.py", 5), own("complexity", "a.py", 4),
	}
}

func govet(message string) finding.Finding {
	hit := delegated("golangci-lint/govet", "golangci-lint", "a.go", 7)
	hit.Message = message
	return hit
}

func TestDrop(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		given []finding.Finding
		want  []finding.Finding
	}{
		{
			name: "ruff twins of the swallow, log and certificate checks go",
			given: []finding.Finding{
				delegated(
					"ruff/ble001",
					"ruff",
					"a.py",
					3,
				),
				delegated("ruff/s110", "ruff", "a.py", 3),
				own("swallowed-error", "a.py", 3),
				delegated("ruff/g004", "ruff", "a.py", 5),
				own("interpolated-log", "a.py", 5),
				delegated("ruff/s501", "ruff", "a.py", 7),
				own("tls-verify-off", "a.py", 7),
				delegated("ruff/s113", "ruff", "a.py", 9),
				own("tls-verify-off", "a.py", 9),
			},
			want: []finding.Finding{
				own("swallowed-error", "a.py", 3), own("interpolated-log", "a.py", 5),
				own("tls-verify-off", "a.py", 7),
				delegated("ruff/s113", "ruff", "a.py", 9), own("tls-verify-off", "a.py", 9),
			},
		},
		{
			name: "external twin on the same line goes",
			given: []finding.Finding{
				delegated("ruff/c901", "ruff", "a.py", 4), own("complexity", "a.py", 4),
			},
			want: []finding.Finding{own("complexity", "a.py", 4)},
		},
		{
			name: "golangci and biome twins go too",
			given: []finding.Finding{
				delegated("golangci-lint/cyclop", "golangci-lint", "a.go", 9),
				delegated("biome-lint/noconsole", "biome-lint", "a.ts", 2),
				own("complexity/function", "a.go", 9), own("stray-output", "a.ts", 2),
			},
			want: []finding.Finding{
				own("complexity/function", "a.go", 9), own("stray-output", "a.ts", 2),
			},
		},
		{
			name: "govet shadow twin goes and another govet check stays",
			given: []finding.Finding{
				govet(`shadow: declaration of "err" shadows declaration at line 3`),
				govet("printf: missing argument"),
				own("shadowing", "a.go", 7),
			},
			want: []finding.Finding{
				govet("printf: missing argument"), own("shadowing", "a.go", 7),
			},
		},
		{
			name:  "external with no IR twin stays",
			given: []finding.Finding{delegated("ruff/f401", "ruff", "a.py", 1)},
			want:  []finding.Finding{delegated("ruff/f401", "ruff", "a.py", 1)},
		},
		{
			name:  "paired code on another line stays",
			given: apartRows(),
			want:  apartRows(),
		},
		{
			name:  "complexity of another measurement does not suppress",
			given: lengthOnlyRows(),
			want:  lengthOnlyRows(),
		},
		{
			name:  "the kept IR finding takes the higher severity of the pair",
			given: loudRows(),
			want:  []finding.Finding{louder(own("stray-output", "a.ts", 2))},
		},
		{
			name: "twin of a different IR analyzer does not suppress",
			given: []finding.Finding{
				delegated("ruff/c901", "ruff", "a.py", 4), own("control-flow", "a.py", 4),
			},
			want: []finding.Finding{
				delegated("ruff/c901", "ruff", "a.py", 4), own("control-flow", "a.py", 4),
			},
		},
		{
			name: "nestif is covered by the nested if finding on its line",
			given: []finding.Finding{
				delegated("golangci-lint/nestif", "golangci-lint", "a.go", 4),
				own("control-flow/nested-if", "a.go", 4),
			},
			want: []finding.Finding{own("control-flow/nested-if", "a.go", 4)},
		},
		{
			name: "findings with no line are never paired",
			given: []finding.Finding{
				delegated("ruff/c901", "ruff", "a.py", 0), own("complexity", "a.py", 0),
			},
			want: []finding.Finding{
				delegated("ruff/c901", "ruff", "a.py", 0), own("complexity", "a.py", 0),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Drop(testCase.given)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func withSeverity(hit finding.Finding, severity finding.Severity) finding.Finding {
	hit.Severity = severity
	return hit
}

func TestDrop_Severity(t *testing.T) {
	t.Parallel()

	params := finding.Finding{
		AnalyzerID: "complexity", File: "a.go", Line: 3, Message: "Busy has 9 parameters, max 5",
	}
	cyclop := withSeverity(
		delegated("golangci-lint/cyclop", "golangci-lint", "a.go", 3), finding.SeverityError,
	)
	gocyclo := withSeverity(
		delegated("golangci-lint/gocyclo", "golangci-lint", "a.go", 3), finding.SeverityInfo,
	)
	raised := withSeverity(own("complexity", "a.go", 3), finding.SeverityError)
	testCases := []struct {
		name  string
		given []finding.Finding
		want  []finding.Finding
	}{
		{
			name:  "the loudest of several externals at one spot wins",
			given: []finding.Finding{cyclop, gocyclo, own("complexity", "a.go", 3)},
			want:  []finding.Finding{raised},
		},
		{
			name:  "an IR finding louder than its external keeps its own severity",
			given: []finding.Finding{gocyclo, raised},
			want:  []finding.Finding{raised},
		},
		{
			name:  "an IR finding of another kind on a raised line is not raised",
			given: []finding.Finding{cyclop, own("complexity", "a.go", 3), params},
			want:  []finding.Finding{raised, params},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Drop(testCase.given)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestDrop_ReminderKeepsItsSeverity(t *testing.T) {
	t.Parallel()

	hit := finding.Finding{
		AnalyzerID: "loose-dict", File: "a.go", Line: 3,
		Severity: finding.SeverityReminder, IsReminder: true,
	}
	got := Drop([]finding.Finding{hit})
	if len(got) != 1 || got[0] != hit {
		t.Fatalf("Drop() = %+v, want [%+v]", got, hit)
	}
}
