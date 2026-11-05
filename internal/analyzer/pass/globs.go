package pass

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

type Globs []glob.Pattern

func (params ParamSet) Globs(key string) (patterns Globs, problems []string) {
	for _, source := range params.Strings(key, nil) {
		pattern, err := glob.Compile(source)
		if err != nil {
			problems = append(problems, fmt.Sprintf("invalid %s pattern %q: %v", key, source, err))
			continue
		}
		patterns = append(patterns, pattern)
	}
	return patterns, problems
}

func (globs Globs) Match(path string) bool {
	return slices.ContainsFunc(
		globs,
		func(pattern glob.Pattern) bool { return pattern.Match(path) },
	)
}
