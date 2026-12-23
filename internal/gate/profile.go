package gate

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type defaultStep struct {
	kind    Kind
	run     []string
	env     []string
	decoder string
	skip    []int
}

func pythonEnv() []string {
	return []string{"PYTHONPYCACHEPREFIX={pycache}", "PYTHONDONTWRITEBYTECODE=1"}
}

func defaultTable() map[language.ID][]defaultStep {
	const (
		noTestsPytest     = 5
		noTestsDartLegacy = 65
		noTestsDart       = 79
	)

	return map[language.ID][]defaultStep{
		language.Go: {
			{kind: KindBuild, run: []string{"go", "vet", "./..."}},
			{
				kind: KindTest, decoder: "go-test-json",
				run: []string{"go", "test", "-count=1", "-p", "{parallel}", "-json", "./..."},
			},
		},
		language.Dart: {
			{kind: KindBuild, run: []string{"dart", "analyze"}},
			{
				kind: KindTest,
				run:  []string{"dart", "test"},
				skip: []int{noTestsDartLegacy, noTestsDart},
			},
		},
		language.TypeScript: {
			{kind: KindBuild, run: []string{"tsgo", "--noEmit"}},
		},
		language.Python: {
			{
				kind: KindBuild, env: pythonEnv(),
				run: []string{"python3", "-B", "-m", "compileall", "-q", "."},
			},
			{
				kind: KindTest, env: pythonEnv(), skip: []int{noTestsPytest},
				run: []string{"python3", "-B", "-m", "pytest", "-q", "-p", "no:cacheprovider"},
			},
		},
		language.Rust: {
			{kind: KindBuild, run: []string{"cargo", "check", "--locked", "--all-targets"}},
			{kind: KindTest, run: []string{"cargo", "test", "--locked"}},
			{
				kind: KindLint,
				run: []string{
					"cargo",
					"clippy",
					"--locked",
					"--all-targets",
					"--",
					"-D",
					"warnings",
				},
			},
		},
		language.Terraform: {
			{kind: KindLint, run: []string{"terraform", "fmt", "-check", "-recursive"}},
		},
		language.Nix: {
			{
				kind: KindBuild,
				run:  []string{"nix", "flake", "check", "--no-build", "--no-write-lock-file"},
			},
		},
		language.JavaScript: nil,
		language.Svelte:     nil,
	}
}

func defaultSteps(input Input, kind Kind) Plan {
	table := defaultTable()
	var plan Plan
	for _, lang := range slices.Sorted(maps.Keys(input.Roots)) {
		dirs := input.Roots[lang]
		if len(dirs) == 0 {
			continue
		}
		var matched bool
		specs, isKnown := table[lang]
		for _, spec := range specs {
			if spec.kind != kind {
				continue
			}
			matched = true
			for _, dir := range dirs {
				plan = append(plan, input.checked(input.defaultStep(lang, dir, spec)))
			}
		}
		if !matched && kind != KindLint && isKnown {
			plan = append(plan, unconfigured(input, lang, kind))
		}
	}
	return plan
}

func (input Input) defaultStep(lang language.ID, dir string, spec defaultStep) Step {
	run := slices.Clone(spec.run)
	for idx, arg := range run {
		if arg == "{parallel}" {
			run[idx] = strconv.Itoa(input.Settings.Parallel)
		}
	}
	env := slices.Clone(spec.env)
	for idx, entry := range env {
		env[idx] = strings.ReplaceAll(
			entry, "{pycache}", filepath.Join(os.TempDir(), "pulsarules-pycache"),
		)
	}
	if lang == language.Dart && input.Flutter[dir] {
		run[0] = "flutter"
		run = append(run, "--no-pub")
	}
	id := string(lang) + "-" + string(spec.kind)
	if dir != "." {
		id += "@" + dir
	}
	return Step{
		ID: id, Kind: spec.kind, Source: SourceDefault, Lang: lang, Dir: cmp.Or(dir, "."),
		Run: run, Env: env, Decoder: spec.decoder, Timeout: input.Settings.Timeout,
		SkipExits: spec.skip,
	}
}

func unconfigured(input Input, lang language.ID, kind Kind) Step {
	return Step{
		ID: string(lang) + "-" + string(kind), Kind: kind, Source: SourceDefault, Lang: lang,
		Dir: ".", Timeout: input.Settings.Timeout, Status: StatusUnconfigured,
		Reason: "not configured for " + string(lang),
	}
}
