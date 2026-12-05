package formatdrift

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settingsCase struct {
	name        string
	params      pass.ParamSet
	want        settings
	wantProblem string
}

func settingsCases() []settingsCase {
	return []settingsCase{
		{
			name: "no formatters is idle",
			want: settings{concurrency: 4, timeout: 30 * time.Second},
		},
		{
			name: "formatters build every argv from constants",
			params: pass.ParamSet{
				ParamFormatters:  []any{"gofumpt", "gofmt", "goimports", "golines"},
				ParamMaxLen:      72,
				ParamConcurrency: 2,
				ParamTimeout:     5,
			},
			want: settings{
				commands: [][]string{
					{"gofumpt", "-l"},
					{"gofmt", "-l"},
					{"goimports", "-l"},
					{"golines", "--dry-run", "-m", "72"},
				},
				concurrency: 2,
				timeout:     5 * time.Second,
			},
		},
		{
			name:        "unknown formatter name",
			params:      pass.ParamSet{ParamFormatters: []string{"touch"}},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamFormatters,
		},
		{
			name:        "name with arguments",
			params:      pass.ParamSet{ParamFormatters: []string{"golines --base-formatter=bash"}},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamFormatters,
		},
		{
			name:        "flag-only entry",
			params:      pass.ParamSet{ParamFormatters: []string{"gofmt -cpuprofile=/x"}},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamFormatters,
		},
		{
			name:        "absolute path to an enum name",
			params:      pass.ParamSet{ParamFormatters: []string{"/usr/bin/gofumpt"}},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamFormatters,
		},
		{
			name:        "the removed commands key is rejected as unknown",
			params:      pass.ParamSet{"commands": []string{"gofumpt -l"}},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: "commands",
		},
		{
			name:        "zero timeout",
			params:      pass.ParamSet{ParamTimeout: 0},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamTimeout,
		},
		{
			name:        "negative timeout",
			params:      pass.ParamSet{ParamTimeout: -3},
			want:        settings{concurrency: 4, timeout: 30 * time.Second},
			wantProblem: ParamTimeout,
		},
	}
}

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 || got.isListed || got.formatters != nil || got.maxLen != 0 ||
		got.concurrency != 4 || got.timeoutSeconds != 30 {
		t.Fatalf("settings = %+v, problems = %q", got, problems)
	}
	wantNames := []string{ParamFormatters, ParamMaxLen, ParamConcurrency, ParamTimeout}
	specs := schema().Specs()
	for idx, spec := range specs {
		if spec.Name != wantNames[idx] {
			t.Fatalf("spec %d = %q, want %q", idx, spec.Name, wantNames[idx])
		}
	}
	if len(specs) != len(wantNames) {
		t.Fatalf("specs = %d, want %d", len(specs), len(wantNames))
	}
}

func TestSchema_WrongType(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(pass.ParamSet{ParamConcurrency: "many"})
	if len(problems) != 1 || got.concurrency != 4 {
		t.Fatalf("settings = %+v, problems = %q", got, problems)
	}
}

func TestReadSettings(t *testing.T) {
	t.Parallel()

	for _, testCase := range settingsCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := readSettings(testCase.params, nil)
			problems := got.problems
			got.problems = nil
			if testCase.wantProblem == "" && len(problems) != 0 {
				t.Fatalf("unexpected problems %v", problems)
			}
			if testCase.wantProblem != "" &&
				(len(problems) != 1 || !strings.Contains(problems[0], testCase.wantProblem)) {
				t.Fatalf("problems %v, want one naming %q", problems, testCase.wantProblem)
			}
			if !reflect.DeepEqual(got.commands, testCase.want.commands) ||
				got.concurrency != testCase.want.concurrency ||
				got.timeout != testCase.want.timeout {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}
