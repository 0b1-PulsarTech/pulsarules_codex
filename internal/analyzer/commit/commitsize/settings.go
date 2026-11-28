package commitsize

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID = "commit-size"

	ParamMaxAdded            = "max_added"
	ParamGenerated           = "generated"
	ParamExempt              = "exempt"
	ParamAllowMixedGenerated = "allow_mixed_generated"
)

type settings struct {
	maxAdded  int
	generated pass.Globs
	exempt    pass.Globs
	isMixedOK bool
	problems  []string
}

func readSettings(params pass.ParamSet) settings {
	const defaultMaxAdded = 900
	generated, genProblems := params.GlobsPlus(ParamGenerated, pass.DefaultGeneratedGlobs())
	exempt, exemptProblems := params.GlobsPlus(ParamExempt, defaultExempt())
	return settings{
		maxAdded:  params.Int(ParamMaxAdded, defaultMaxAdded),
		generated: generated,
		exempt:    exempt,
		isMixedOK: params.Bool(ParamAllowMixedGenerated, false),
		problems:  append(genProblems, exemptProblems...),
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
		},
	}
}
