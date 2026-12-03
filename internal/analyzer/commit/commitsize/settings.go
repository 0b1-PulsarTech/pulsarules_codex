package commitsize

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/derived"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID = "commit-size"

	ParamMaxAdded            = "max_added"
	ParamGenerated           = "generated"
	ParamExempt              = "exempt"
	ParamAllowMixedGenerated = "allow_mixed_generated"
	ParamDerived             = "derived"
)

type settings struct {
	maxAdded  int
	generated pass.Globs
	exempt    pass.Globs
	derived   []derived.Pair
	isMixedOK bool
	problems  []string
}

func readSettings(params pass.ParamSet) settings {
	const defaultMaxAdded = 900
	generated, genProblems := params.GlobsPlus(
		ParamGenerated, append(pass.DefaultGeneratedGlobs(), "**/.terraform.lock.hcl"),
	)
	exempt, exemptProblems := params.GlobsPlus(ParamExempt, defaultExempt())
	pairs, pairProblems := derived.ReadPairs(params, ParamDerived)
	return settings{
		maxAdded:  params.Int(ParamMaxAdded, defaultMaxAdded),
		generated: generated,
		exempt:    exempt,
		derived:   pairs,
		isMixedOK: params.Bool(ParamAllowMixedGenerated, false),
		problems:  slices.Concat(genProblems, exemptProblems, pairProblems),
	}
}

func defaultExempt() []string {
	return []string{"**/go.sum", "**/*.lock", "**/package-lock.json", "**/pubspec.lock"}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:   ID,
		Rule: "commits",
		Params: []string{
			ParamMaxAdded,
			ParamGenerated,
			ParamExempt,
			ParamAllowMixedGenerated,
			ParamDerived,
		},
	}
}
