package langconfig

import (
	"slices"
	"strings"
)

func Comparator(base string) func(before, after string) ([]string, []string, error) {
	switch {
	case base == "analysis_options.yaml":
		return dartWeakened
	case base == "ruff.toml", base == ".ruff.toml", base == "pyproject.toml":
		return func(before, after string) (weakened, relaxed []string, err error) {
			return ruffWeakened(base, before, after)
		}
	case strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json"):
		return tsconfigWeakened
	case slices.Contains(eslintLegacyNames(), base):
		return eslintLegacyWeakened
	case strings.HasPrefix(base, "eslint.config."):
		return eslintFlatWeakened
	}
	return nil
}

func eslintLegacyNames() []string {
	return []string{".eslintrc", ".eslintrc.json", ".eslintrc.yml", ".eslintrc.yaml"}
}
