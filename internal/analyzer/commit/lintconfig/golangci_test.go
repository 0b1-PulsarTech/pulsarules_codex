package lintconfig

import (
	"math"
	"slices"
	"testing"
)

type golangciCase struct {
	name    string
	base    string
	staged  string
	want    []string
	wantErr bool
}

func golangciCases() []golangciCase {
	return slices.Concat(addedCases(), narrowedCases(), modeCases())
}

func addedCases() []golangciCase {
	return []golangciCase{
		{
			name:   "disable added",
			base:   "linters:\n  disable: [gosec]\n",
			staged: "linters:\n  disable: [gosec, errcheck]\n",
			want:   []string{"linters.disable: \"errcheck\""},
		},
		{
			name:   "v2 exclusion rule added",
			base:   "linters:\n  exclusions:\n    paths: [gen]\n",
			staged: "linters:\n  exclusions:\n    paths: [gen]\n    rules:\n      - path: x_test.go\n        linters: [gosec]\n",
			want: []string{
				"linters.exclusions.rules: {\"linters\":[\"gosec\"],\"path\":\"x_test.go\"}",
			},
		},
		{
			name:   "v1 exclude rule added to new file",
			base:   "",
			staged: "issues:\n  exclude-rules:\n    - text: boom\n",
			want:   []string{"issues.exclude-rules: {\"text\":\"boom\"}"},
		},
		{
			name:   "entry removed or reordered is not a weakening",
			base:   "linters:\n  disable: [a, b]\n",
			staged: "linters:\n  disable: [b]\n",
		},
	}
}

func modeCases() []golangciCase {
	return []golangciCase{
		{
			name:   "v1 disable-all turned on",
			base:   "linters:\n  enable: [funlen]\n",
			staged: "linters:\n  disable-all: true\n  enable: [funlen]\n",
			want:   []string{"linters.disable-all: turned on"},
		},
		{
			name:   "v1 disable-all already on is fine",
			base:   "linters:\n  disable-all: true\n",
			staged: "linters:\n  disable-all: true\n  enable: [funlen]\n",
		},
		{
			name:   "v1 fast turned on",
			base:   "linters:\n  enable: [funlen]\n",
			staged: "linters:\n  fast: true\n  enable: [funlen]\n",
			want:   []string{"linters.fast: turned on"},
		},
		{
			name:   "v1 fast turned off is fine",
			base:   "linters:\n  fast: true\n",
			staged: "linters:\n  fast: false\n",
		},
	}
}

func narrowedCases() []golangciCase {
	return []golangciCase{
		{
			name:   "linter removed from the enable list",
			base:   "linters:\n  default: none\n  enable: [errcheck, funlen]\n",
			staged: "linters:\n  default: none\n  enable: [errcheck]\n",
			want:   []string{"linters.enable: removed \"funlen\""},
		},
		{
			name:   "formatter removed from the enable list",
			base:   "formatters:\n  enable: [gofumpt, golines]\n",
			staged: "formatters:\n  enable: [gofumpt]\n",
			want:   []string{"formatters.enable: removed \"golines\""},
		},
		{
			name:   "enable list reordered or grown is fine",
			base:   "linters:\n  enable: [a, b]\n",
			staged: "linters:\n  enable: [c, b, a]\n",
		},
		{
			name:   "default moved from all to none",
			base:   "linters:\n  default: all\n  enable: [errcheck, govet]\n",
			staged: "linters:\n  default: none\n  enable: [errcheck, govet]\n",
			want:   []string{"linters.default: moved from all to none"},
		},
		{
			name:   "default moved from absent to none",
			base:   "linters:\n  enable: [a]\n",
			staged: "linters:\n  default: none\n  enable: [a]\n",
			want:   []string{"linters.default: moved from standard to none"},
		},
		{
			name:   "default moved up is fine",
			base:   "linters:\n  default: none\n",
			staged: "linters:\n  default: standard\n",
		},
		{
			name:   "unknown default ignored",
			base:   "linters:\n  default: all\n",
			staged: "linters:\n  default: loud\n",
		},
		{
			name:   "v1 enable-all turned off",
			base:   "linters:\n  enable-all: true\n",
			staged: "linters:\n  enable-all: false\n",
			want:   []string{"linters.enable-all: moved from true to false"},
		},
		{
			name:   "v1 enable-all removed",
			base:   "linters:\n  enable-all: true\n",
			staged: "linters:\n  disable: []\n",
			want:   []string{"linters.enable-all: moved from true to false"},
		},
		{
			name:   "v1 enable-all turned on is fine",
			base:   "linters:\n  enable-all: false\n",
			staged: "linters:\n  enable-all: true\n",
		},
		{
			name:   "unrelated change ignored",
			base:   "run:\n  timeout: 1m\n",
			staged: "run:\n  timeout: 5m\n",
		},
		{name: "bad staged yaml", base: "", staged: "a: [", wantErr: true},
		{name: "bad base yaml", base: "a: [", staged: "a: 1", wantErr: true},
	}
}

func TestGolangciWeakened(t *testing.T) {
	t.Parallel()

	for _, testCase := range golangciCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := golangciWeakened(testCase.base, testCase.staged)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCanonical_FallsBackWhenNotJSON(t *testing.T) {
	t.Parallel()

	if got := canonical(math.NaN()); got != "NaN" {
		t.Fatalf("got %q, want the fmt fallback", got)
	}
}
