package pass

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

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

func (params ParamSet) GlobsPlus(key string, defaults []string) (Globs, []string) {
	// A configured list adds to the defaults, so a vendor drop never re-counts go.sum.
	merged := append(slices.Clone(defaults), params.Strings(key, nil)...)
	return ParamSet{key: merged}.Globs(key)
}

const ParamTestSupport = "test_support"

func DefaultTestSupportGlobs() []string {
	return []string{
		"**/testutil/**", "**/*test/**", "**/tests/**",
		"**/fixtures/**", "**/genfixtures/**", "**/dbtest/**",
	}
}

func TestSupport[Settings any](set func(*Settings, Globs)) Field[Settings] {
	return GlobList(
		ParamTestSupport, "globs of test-support code judged like test files",
		DefaultTestSupportGlobs(), set,
	)
}

func (fc FileChange) WithTestSupport(support Globs) FileChange {
	fc.IsTest = fc.IsTest || support.Match(filepath.ToSlash(fc.Path))
	return fc
}

func DefaultGeneratedGlobs() []string {
	return []string{
		"**/*.pb.go", "**/*.pb.gw.go", "**/*_gen.go", "**/*.gen.go", "**/*_generated.go",
		"**/*.sql.go", "**/*.g.dart", "**/*.freezed.dart", "**/*.pb.dart", "**/*.generated.ts",
	}
}

type GeneratedGlobs struct{ Defaults, Project Globs }

func (globs GeneratedGlobs) Decides(path string) bool {
	// The header need not be read when the name settles the question.
	if globs.Project.Match(path) {
		return true
	}
	return globs.Defaults.Match(path) && !strings.HasSuffix(path, ".go")
}

func (globs GeneratedGlobs) IsGenerated(path string, isRead, isMarked bool) bool {
	// A marker wins; an unread default .go file or a non-go default falls back to the name.
	if isMarked || globs.Project.Match(path) {
		return true
	}
	if !globs.Defaults.Match(path) {
		return false
	}
	return !strings.HasSuffix(path, ".go") || !isRead
}

type SupportSettings struct{ globs Globs }

func TestSupportSchema() Schema[SupportSettings] {
	return NewSchema(TestSupport(func(cfg *SupportSettings, value Globs) { cfg.globs = value }))
}

func (ctx *Context) TestSupport(analyzerID string) Globs {
	settings, _ := TestSupportSchema().Decode(ctx.Params(analyzerID))
	return settings.globs
}
