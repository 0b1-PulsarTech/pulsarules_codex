package gate

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	Kind   string
	Source string
	Status string
	Scope  string
	Stage  string
)

const (
	StageMerge   Stage = "merge"
	StageRelease Stage = "release"
)

const (
	ScopeChanged Scope = "changed"
	ScopeFull    Scope = "full"
)

const (
	KindBuild      Kind = "build"
	KindTest       Kind = "test"
	KindLint       Kind = "lint"
	KindGovernance Kind = "governance"
	KindHistory    Kind = "history"
	KindValidate   Kind = "validate"
	KindLeak       Kind = "leak"
)

const (
	SourceConfig  Source = "config"
	SourceRunner  Source = "runner"
	SourceDefault Source = "default"
	SourceBuiltin Source = "builtin"
)

const (
	StatusReady        Status = "ready"
	StatusUnavailable  Status = "unavailable"
	StatusUnconfigured Status = "unconfigured"
	StatusUntrusted    Status = "untrusted"
	StatusSkipped      Status = "skipped"
)

type Step struct {
	ID       string
	Kind     Kind
	Source   Source
	Lang     language.ID
	Dir      string
	Run      []string
	Env      []string
	Decoder  string
	Timeout  time.Duration
	Optional bool
	Status   Status
	Reason   string
	Options  map[string]string
	Trust    pass.CommandTrust
	// SkipExits lists exit codes that mean "nothing to run" and report as skipped.
	SkipExits  []int
	Origin     []Origin
	StageArgs  []string
	StageLacks []string
	// argsAt is where an added argument goes in Run; zero appends it.
	argsAt      int
	releaseArgs []string
	// isReplaced marks a command of the repository, which a stage reads and never extends.
	isReplaced bool
}

func (step Step) IsRunnable() bool {
	return step.Status == StatusReady
}

type Input struct {
	Settings   gatecfg.Settings
	Steps      gatecfg.Steps
	Targets    map[string]string
	Env        []gatecfg.LayerEnv
	Disable    []gatecfg.Disabled
	Declared   []string
	Roots      map[language.ID][]string
	Flutter    map[string]bool
	GoWork     []string
	Delegated  []string
	Range      string
	Scope      Scope
	Stage      Stage
	HasOverlay bool
	GoLint     GoLint
	HasTool    func(name string) bool
	Layers     map[gatecfg.Key]gatecfg.Layer
}

type Plan []Step

func Build(input Input) Plan {
	input = input.withoutDisabledGovernance()
	var changes gatecfg.Steps
	input.Steps, changes = input.Steps.Split()
	var plan Plan
	for _, kind := range []Kind{KindBuild, KindTest, KindLint} {
		plan = append(plan, resolveKind(input, kind)...)
	}
	declared := declaredKinds(input)
	for _, step := range builtinSteps(input) {
		if !declared[step.Kind] {
			plan = append(plan, step)
		}
	}
	for _, step := range input.Steps {
		kind := Kind(step.Kind)
		if kind != KindBuild && kind != KindTest && kind != KindLint {
			plan = append(plan, input.configStep(step, kind))
		}
	}
	input.addGateEnv(plan, changes)
	input.adjust(plan, changes)
	// After the overrides, so a flag the repository already adds is not doubled.
	if input.Stage == StageRelease {
		release(plan)
	}
	input.disable(plan)
	return plan
}
