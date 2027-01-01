package gatecfg

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func kinds() []string {
	return []string{"build", "test", "lint", "governance", "leak", "validate"}
}

func (entry *Entry) Check(root *strictyaml.Field, problems *strictyaml.Problems) {
	const maxParallel, maxFlakeReruns = 64, 3
	gate := root.Key("gate")
	if entry.Parallel < 0 || entry.Parallel > maxParallel {
		problems.Report(gate.Key("parallel"), "%d is out of range (want 1..%d)",
			entry.Parallel, maxParallel)
	}
	if reruns := entry.FlakeReruns; reruns != nil && (*reruns < 0 || *reruns > maxFlakeReruns) {
		problems.Report(gate.Key("flake_reruns"), "%d is out of range (want 0..%d)",
			*reruns, maxFlakeReruns)
	}
	checkDuration(problems, gate.Key("timeout"), entry.Timeout)
	if entry.MemoryMax != "" && !validSize(entry.MemoryMax) {
		problems.Report(gate.Key("memory_max"), "invalid size %q (want digits and K, M, G or T)",
			strictyaml.ClipValue(entry.MemoryMax))
	}
	if err := finding.ValidateSeverityName(entry.Governance.FailOn); err != nil {
		problems.Report(gate.Key("governance").Key("fail_on"), "unknown severity %q (want %s)",
			strictyaml.ClipValue(entry.Governance.FailOn),
			strings.Join(finding.SeverityNames(), "|"))
	}
	checkChoice(
		problems,
		gate.Key("leak"),
		"mode",
		entry.Leak,
		[]string{"required", "optional", "off"},
	)
	checkChoice(
		problems,
		gate.Key("validate"),
		"mode",
		entry.Validate,
		[]string{"auto", "on", "off"},
	)
	checkChoice(
		problems,
		gate.Key("runner"),
		"runner",
		entry.Runner,
		[]string{"task", "make", "just"},
	)
	checkChoice(problems, gate.Key("merge").Key("strategy"), "strategy",
		entry.Merge.Strategy, []string{"rebase", "merge"})
	if message := entry.Merge.Message; message != "" && !strings.Contains(message, "{branch}") {
		problems.Report(gate.Key("merge").Key("message"), "must contain {branch}")
	}
	for _, kind := range slices.Sorted(maps.Keys(entry.Targets)) {
		checkChoice(problems, gate.Key("targets").Key(kind), "kind", kind, kinds())
	}
	checkEnv(problems, gate.Key("env"), entry.Env)
	entry.Steps.check(gate.Key("steps"), problems)
	checkDisabled(problems, gate.Key("disable"), entry.Disable)
}

func (steps Steps) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	declarations, _ := steps.Split()
	declared := make(map[string]bool, len(declarations))
	for _, step := range declarations {
		declared[step.Layer.naming(step.ID)] = true
	}
	seen := make(map[string]bool, len(steps))
	for idx, step := range steps {
		at := field.Item(idx)
		if step.Kind == "" {
			step.checkAdjustment(problems, at, seen, declared)
		} else {
			step.checkDeclaration(problems, at, seen)
		}
		if step.Dir != "" && !filepath.IsLocal(step.Dir) {
			problems.Report(at.Key("dir"), "%q must be a relative path inside the project",
				strictyaml.ClipValue(step.Dir))
		}
		checkEnv(problems, at.Key("env"), step.Env)
		checkChoice(problems, at.Key("decoder"), "decoder", step.Decoder, []string{"go-test-json"})
		checkDuration(problems, at.Key("timeout"), step.Timeout)
	}
}

func (step Step) checkDeclaration(
	problems *strictyaml.Problems, at *strictyaml.Field, seen map[string]bool,
) {
	checkStepID(problems, at.Key("id"), step.ID, step.Layer, seen)
	checkChoice(problems, at.Key("kind"), "kind", step.Kind, kinds())
	if len(step.Run) == 0 {
		problems.Report(at.Key("run"), "required")
	}
	// A declaration's command is what a trust grant covers, so it stays in one list.
	if len(step.Args) > 0 {
		problems.Report(at.Key("args"), "only a step without kind takes args; put them in run")
	}
}

func checkEnv(problems *strictyaml.Problems, field *strictyaml.Field, pairs []string) {
	for idx, pair := range pairs {
		if name, _, found := strings.Cut(pair, "="); !found || name == "" {
			problems.Report(field.Item(idx), "%q is not NAME=value", strictyaml.ClipValue(pair))
		}
	}
}

func checkStepID(
	problems *strictyaml.Problems, field *strictyaml.Field,
	id string, layer Layer, seen map[string]bool,
) {
	named := layer.naming(id)
	switch {
	case id == "":
		problems.Report(field, "required")
	case !isStepID(id):
		reportID(problems, field, id)
	case seen[named]:
		problems.Report(field, "duplicate id %q", strictyaml.ClipValue(id))
	}
	seen[named] = true
}

func isStepID(id string) bool {
	const maxIDBytes = 64
	const idAlnum = "abcdefghijklmnopqrstuvwxyz0123456789"
	return id != "" && len(id) <= maxIDBytes && strings.Trim(id, idAlnum+"_-") == "" &&
		strings.Contains(idAlnum, id[:1])
}

func reportID(problems *strictyaml.Problems, field *strictyaml.Field, id string) {
	problems.Report(field, "%q is not a valid id (want [a-z0-9][a-z0-9_-]*, at most 64 bytes)",
		strictyaml.ClipValue(id))
}

func checkChoice(
	problems *strictyaml.Problems, field *strictyaml.Field, noun, value string, want []string,
) {
	if value == "" || slices.Contains(want, value) {
		return
	}
	problems.Report(field, "unknown %s %q (want %s)", noun, strictyaml.ClipValue(value),
		strings.Join(want, "|"))
}

func checkDuration(problems *strictyaml.Problems, field *strictyaml.Field, value string) {
	if value == "" {
		return
	}
	parsed, err := time.ParseDuration(value)
	switch {
	case err != nil:
		problems.Report(field, "invalid duration %q", strictyaml.ClipValue(value))
	case parsed <= 0:
		problems.Report(field, "must be positive")
	}
}

func validSize(value string) bool {
	digits := strings.TrimRight(value, "KMGTkmgt")
	if digits == "" || len(value)-len(digits) > 1 {
		return false
	}
	return strings.Trim(digits, "0123456789") == ""
}
