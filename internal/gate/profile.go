package gate

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	profile struct {
		lang  language.ID
		steps []profileStep
	}

	profileStep struct {
		kind        Kind
		run         []string
		env         []string
		decoder     string
		skip        []int
		releaseArgs []string
	}
)

// argsSlot marks where added arguments go when the end of the command is too late for them.
const argsSlot = "{args}"

func pythonEnv() []string {
	return []string{"PYTHONPYCACHEPREFIX={pycache}", "PYTHONDONTWRITEBYTECODE=1"}
}

func profiles() []profile {
	const (
		noTestsPytest     = 5
		noTestsDartLegacy = 65
		noTestsDart       = 79
	)

	return []profile{
		goProfile(),
		{lang: language.Dart, steps: []profileStep{
			{kind: KindBuild, run: []string{"dart", "analyze"}},
			{
				kind: KindTest,
				run:  []string{"dart", "test"},
				skip: []int{noTestsDartLegacy, noTestsDart},
			},
		}},
		{lang: language.TypeScript, steps: []profileStep{
			{kind: KindBuild, run: []string{"tsgo", "--noEmit"}},
		}},
		{lang: language.Python, steps: []profileStep{
			{
				kind: KindBuild, env: pythonEnv(),
				run: []string{"python3", "-B", "-m", "compileall", "-q", "."},
			},
			{
				kind: KindTest, env: pythonEnv(), skip: []int{noTestsPytest},
				run: []string{"python3", "-B", "-m", "pytest", "-q", "-p", "no:cacheprovider"},
			},
		}},
		{lang: language.Rust, steps: []profileStep{
			{kind: KindBuild, run: []string{"cargo", "check", "--locked", "--all-targets"}},
			{kind: KindTest, run: []string{"cargo", "test", "--locked"}},
			{kind: KindLint, run: []string{
				"cargo", "clippy", "--locked", "--all-targets", "--", "-D", "warnings",
			}},
		}},
		{lang: language.Terraform, steps: []profileStep{
			{kind: KindLint, run: []string{"terraform", "fmt", "-check", "-recursive"}},
		}},
		{lang: language.Nix, steps: []profileStep{
			{
				kind: KindBuild,
				run:  []string{"nix", "flake", "check", "--no-build", "--no-write-lock-file"},
			},
		}},
		{lang: language.JavaScript},
		{lang: language.Svelte},
	}
}

func profileFor(lang language.ID) (profile, bool) {
	table := profiles()
	idx := slices.IndexFunc(table, func(entry profile) bool { return entry.lang == lang })
	if idx < 0 {
		return profile{}, false
	}
	return table[idx], true
}

func defaultSteps(input Input, kind Kind) Plan {
	var plan Plan
	for _, lang := range slices.Sorted(maps.Keys(input.Roots)) {
		dirs := input.Roots[lang]
		if len(dirs) == 0 {
			continue
		}
		var matched bool
		entry, isKnown := profileFor(lang)
		for _, spec := range entry.steps {
			if spec.kind != kind {
				continue
			}
			matched = true
			for _, dir := range input.stepDirs(lang, kind, dirs) {
				plan = append(plan, input.profileStep(lang, dir, spec))
			}
		}
		if !matched && kind != KindLint && isKnown {
			plan = append(plan, unconfigured(input, lang, kind))
		}
	}
	return plan
}

func (input Input) profileStep(lang language.ID, dir string, spec profileStep) Step {
	run := slices.Clone(spec.run)
	var shown []gatecfg.Key
	for idx, arg := range run {
		if arg == "{parallel}" {
			run[idx] = strconv.Itoa(input.Settings.Parallel)
			shown = append(shown, gatecfg.KeyParallel)
		}
	}
	argsAt := max(slices.Index(run, argsSlot), 0)
	if argsAt > 0 {
		run = slices.Delete(run, argsAt, argsAt+1)
	}
	env := slices.Clone(spec.env)
	for idx, entry := range env {
		env[idx] = strings.ReplaceAll(
			entry, "{pycache}", filepath.Join(os.TempDir(), "pulsarules-pycache"),
		)
	}
	if lang == language.Go && dir == "." && spec.kind != KindLint && len(input.GoWork) > 0 {
		run = workspaceRun(run, input.GoWork)
	}
	if lang == language.Dart && input.Flutter[dir] {
		run[0] = "flutter"
		run = append(run, "--no-pub")
	}
	id := string(lang) + "-" + string(spec.kind)
	if dir != "." {
		id += "@" + dir
	}
	step := Step{
		ID: id, Kind: spec.kind, Source: SourceDefault, Lang: lang, Dir: cmp.Or(dir, "."),
		Run: run, Env: env, Decoder: spec.decoder, Timeout: input.Settings.Timeout,
		SkipExits: spec.skip, argsAt: argsAt, releaseArgs: spec.releaseArgs,
		Origin: OriginsOf(input.Layers, gatecfg.LayerProfile, shown...),
	}
	if lang == language.Go && spec.kind == KindLint {
		return input.goLintStep(step)
	}
	return input.checked(step)
}

func unconfigured(input Input, lang language.ID, kind Kind) Step {
	return Step{
		ID: string(lang) + "-" + string(kind), Kind: kind, Source: SourceDefault, Lang: lang,
		Dir: ".", Timeout: input.Settings.Timeout, Status: StatusUnconfigured,
		Reason: "not configured for " + string(lang),
		Origin: OriginsOf(input.Layers, gatecfg.LayerProfile),
	}
}
