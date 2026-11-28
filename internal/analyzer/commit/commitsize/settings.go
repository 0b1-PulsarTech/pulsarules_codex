package commitsize

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID = "commit-size"

	ParamMaxAdded            = "max_added"
	ParamGenerated           = "generated"
	ParamExempt              = "exempt"
	ParamAllowMixedGenerated = "allow_mixed_generated"
	ParamGeneratedInGit      = "generated_in_git"
)

type settings struct {
	maxAdded    int
	generated   pass.Globs
	exempt      pass.Globs
	isMixedOK   bool
	isCommitted bool
	problems    []string
}

func readSettings(params pass.ParamSet) settings {
	const defaultMaxAdded = 900
	generated, genProblems := globsPlus(params, ParamGenerated, defaultGenerated())
	exempt, exemptProblems := globsPlus(params, ParamExempt, defaultExempt())
	return settings{
		maxAdded:    params.Int(ParamMaxAdded, defaultMaxAdded),
		generated:   generated,
		exempt:      exempt,
		isMixedOK:   params.Bool(ParamAllowMixedGenerated, false),
		isCommitted: params.Bool(ParamGeneratedInGit, true),
		problems:    append(genProblems, exemptProblems...),
	}
}

func globsPlus(params pass.ParamSet, key string, defaults []string) (pass.Globs, []string) {
	// A configured list adds to the defaults, so a vendor drop never re-counts go.sum.
	merged := append(slices.Clone(defaults), params.Strings(key, nil)...)
	return pass.ParamSet{key: merged}.Globs(key)
}

func defaultGenerated() []string {
	return []string{
		"**/*.pb.go", "**/*.pb.gw.go", "**/*_gen.go", "**/*.gen.go", "**/*_generated.go",
		"**/*.sql.go", "**/*.g.dart", "**/*.freezed.dart", "**/*.pb.dart", "**/*.generated.ts",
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
			ParamGeneratedInGit,
		},
	}
}
