package commitsize

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/derived"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID = "commit-size"

	ParamMaxAdded            = "max_added"
	ParamGenerated           = "generated"
	ParamExempt              = "exempt"
	ParamAllowMixedGenerated = "allow_mixed_generated"
	ParamDerived             = derived.Key
)

type settings struct {
	maxAdded  int
	generated pass.GeneratedGlobs
	exempt    pass.Globs
	derived   []derived.Pair
	isMixedOK bool
	problems  []string
}

func schema() pass.Schema[settings] {
	const defaultMaxAdded = 900
	return pass.NewSchema(
		pass.Int(
			ParamMaxAdded, "added hand-written lines a commit may carry", defaultMaxAdded,
			func(cfg *settings, value int) { cfg.maxAdded = value },
		).LoosensWhenRaised(),
		pass.GlobList(
			ParamGenerated,
			"globs added to the built-in generated-file list; "+
				"a header decides the .go files on the default list", nil,
			func(cfg *settings, value pass.Globs) { cfg.generated.Project = value },
		),
		pass.GlobList(
			ParamExempt, "globs added to the built-in lock-file list that are not counted", nil,
			func(cfg *settings, value pass.Globs) { cfg.exempt = value },
		),
		pass.Bool(
			ParamAllowMixedGenerated, "let a commit mix generated files with hand-written ones",
			false,
			func(cfg *settings, value bool) { cfg.isMixedOK = value },
		),
		pass.Opaque(
			ParamDerived, "list of {source, generated} glob pairs a commit may regenerate",
			"none", derived.Decode,
			func(cfg *settings, value []derived.Pair) { cfg.derived = value },
		),
	)
}

func readSettings(params pass.ParamSet) settings {
	cfg, problems := schema().Decode(params)
	generatedDefaults, _ := pass.ParamSet(nil).GlobsPlus(
		ParamGenerated, append(pass.DefaultGeneratedGlobs(), "**/.terraform.lock.hcl"),
	)
	exemptDefaults, _ := pass.ParamSet(nil).GlobsPlus(ParamExempt, defaultExempt())
	cfg.generated.Defaults = generatedDefaults
	cfg.exempt = slices.Concat(exemptDefaults, cfg.exempt)
	_, pairProblems := derived.ReadPairs(params, ParamDerived)
	cfg.problems = slices.Concat(slices.DeleteFunc(problems, isOwnedElsewhere), pairProblems)
	return cfg
}

func isOwnedElsewhere(problem string) bool {
	// Bad numbers, flags and pairs have their own reporting; only glob problems stay here.
	return slices.ContainsFunc(
		[]string{ParamMaxAdded, ParamAllowMixedGenerated, ParamDerived},
		func(name string) bool { return strings.HasPrefix(problem, name+":") },
	)
}

func defaultExempt() []string {
	return []string{"**/go.sum", "**/*.lock", "**/package-lock.json", "**/pubspec.lock"}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "commits",
		Summary:  "a commit that adds more than max_added hand-written lines",
		Severity: "error",
		Schema:   schema(),
	}
}
