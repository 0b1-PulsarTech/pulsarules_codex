package gate

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type defaultCase struct {
	name string
	lang language.ID
	dirs []string
	kind Kind
	want string
}

func runDefaultCases(t *testing.T, testCases []defaultCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{testCase.lang: testCase.dirs}
			plan := defaultSteps(input, testCase.kind)
			got := make([]string, 0, len(plan))
			for _, step := range plan {
				got = append(got, strings.Join(step.Run, " "))
			}
			if want := strings.Split(testCase.want, ";"); !slices.Equal(got, want) {
				t.Fatalf("run = %q, want %q", got, want)
			}
		})
	}
}

func TestDefaultSteps_Primary(t *testing.T) {
	t.Parallel()
	runDefaultCases(t, []defaultCase{
		{"go build", language.Go, []string{"."}, KindBuild, "go build -o /dev/null ./..."},
		{
			"go test takes parallel", language.Go,
			[]string{"mod"},
			KindTest,
			"go test -p 4 -json ./...",
		},
		{
			"two go modules",
			language.Go,
			[]string{".", "tools"},
			KindBuild,
			"go build -o /dev/null ./...;go build -o /dev/null ./...",
		},
		{"dart build", language.Dart, []string{"."}, KindBuild, "dart analyze"},
		{"ts build", language.TypeScript, []string{"."}, KindBuild, "tsgo --noEmit"},
		{
			"python test", language.Python,
			[]string{"."},
			KindTest,
			"python3 -B -m pytest -q -p no:cacheprovider",
		},
	})
}

func TestDefaultSteps_Infra(t *testing.T) {
	t.Parallel()
	runDefaultCases(t, []defaultCase{
		{
			"rust lint", language.Rust,
			[]string{"."},
			KindLint,
			"cargo clippy --locked --all-targets -- -D warnings",
		},
		{
			"terraform lint", language.Terraform,
			[]string{"infra"},
			KindLint,
			"terraform fmt -check -recursive",
		},
		{
			"nix build", language.Nix,
			[]string{"."},
			KindBuild,
			"nix flake check --no-build --no-write-lock-file",
		},
	})
}

func TestDefaultSteps_Flutter(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Dart: {"app"}}
	input.Flutter = map[string]bool{"app": true}
	plan := defaultSteps(input, KindTest)
	if len(plan) != 1 || strings.Join(plan[0].Run, " ") != "flutter test --no-pub" {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestDefaultSteps_Unconfigured(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		lang language.ID
		kind Kind
		want Step
	}{
		{
			"svelte has no build",
			language.Svelte,
			KindBuild,
			Step{ID: "svelte-build", Reason: "not configured for svelte"},
		},
		{
			"ts has no test",
			language.TypeScript,
			KindTest,
			Step{ID: "typescript-test", Reason: "not configured for typescript"},
		},
		{
			"nix has no test",
			language.Nix,
			KindTest,
			Step{ID: "nix-test", Reason: "not configured for nix"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{testCase.lang: {"."}}
			plan := defaultSteps(input, testCase.kind)
			if len(plan) != 1 {
				t.Fatalf("plan = %+v", plan)
			}
			got := [3]string{string(plan[0].Status), plan[0].Reason, plan[0].ID}
			want := [3]string{string(StatusUnconfigured), testCase.want.Reason, testCase.want.ID}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDefaultSteps_NoWritesNoNetwork(t *testing.T) {
	t.Parallel()
	runDefaultCases(t, []defaultCase{
		{
			"rust build locked",
			language.Rust,
			[]string{"."},
			KindBuild,
			"cargo check --locked --all-targets",
		},
		{"rust test locked", language.Rust, []string{"."}, KindTest, "cargo test --locked"},
		{
			"python build",
			language.Python,
			[]string{"."},
			KindBuild,
			"python3 -B -m compileall -q .",
		},
		{"terraform has no validate", language.Terraform, []string{"."}, KindBuild, ""},
	})
}

func TestDefaultSteps_PythonEnvAndSkips(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Python: {"."}, language.Dart: {"."}}
	got := defaultSteps(input, KindTest)
	if len(got) != 2 || !slices.Equal(got[1].SkipExits, []int{5}) ||
		!slices.Equal(got[0].SkipExits, []int{65, 79}) {
		t.Fatalf("steps = %+v", got)
	}
	if !strings.HasPrefix(got[1].Env[0], "PYTHONPYCACHEPREFIX=/") {
		t.Fatalf("env = %q", got[1].Env)
	}
}

func TestDefaultSteps_UnknownLanguageEmitsNothing(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{"cobol": {"."}}
	if plan := defaultSteps(input, KindBuild); len(plan) != 0 {
		t.Fatalf("plan = %+v", plan)
	}
}
