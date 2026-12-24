package touched

import (
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type nameSet map[string]bool

func (names nameSet) add(name string) { names[name] = true }

func (names nameSet) sorted() []string { return sortedKeys(names) }

func sortedKeys[Value any](index map[string]Value) []string {
	return slices.Sorted(maps.Keys(index))
}

func buildContext(workspace Workspace) build.Context {
	tagged := build.Default
	var config struct {
		Run struct {
			BuildTags []string `yaml:"build-tags"`
		} `yaml:"run"`
	}
	//nolint:gosec // ConfigPath comes from the project's configured linter file.
	content, err := os.ReadFile(workspace.ConfigPath)
	if err == nil && safeyaml.Unmarshal(content, &config) == nil {
		tagged.BuildTags = config.Run.BuildTags
	}
	for flag := range strings.FieldsSeq(workspace.GoFlags) {
		name, value, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
		if name == "tags" {
			tagged.BuildTags = append(tagged.BuildTags, strings.Split(value, ",")...)
		}
	}
	return tagged
}

func (found *survey) abs(names ...string) string {
	return filepath.Join(append([]string{found.ctx.ProjectDir}, names...)...)
}

func (found *survey) exists(name string) bool {
	_, err := os.Stat(found.abs(name))
	return err == nil
}

func (found *survey) isBuilt(name string) bool {
	matches, err := found.build.MatchFile(found.abs(path.Dir(name)), path.Base(name))
	// A file too broken to read its header is left to the linter, which reports why.
	return err != nil || matches
}

func (found *survey) missingTag(name string) string {
	src, err := os.ReadFile(found.abs(name))
	if err != nil {
		return ""
	}
	parsed, _ := parser.ParseFile(
		token.NewFileSet(), name, src, parser.PackageClauseOnly|parser.ParseComments,
	)
	if parsed == nil {
		return ""
	}
	var tags []string
	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			if expr, parseErr := constraint.Parse(comment.Text); parseErr == nil {
				expr.Eval(func(tag string) bool {
					tags = append(tags, tag)
					return true
				})
			}
		}
	}
	for _, tag := range tags {
		// These two mark files no package is meant to compile; the others are set by Go itself.
		if slices.Contains([]string{"ignore", "tools", "unix", "cgo", "race"}, tag) ||
			isPlatform(tag) {
			continue
		}
		withTag := found.build
		withTag.BuildTags = append(slices.Clone(withTag.BuildTags), tag)
		matches, matchErr := withTag.MatchFile(found.abs(path.Dir(name)), path.Base(name))
		if matchErr == nil && matches {
			return tag
		}
	}
	return ""
}

func isPlatform(tag string) bool {
	// Go exports no list of its platform names, but only those keep a "_name.go" file out.
	probe := build.Context{OpenFile: func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("package probe\n")), nil
	}}
	matches, err := probe.MatchFile("", "probe_"+tag+".go")
	return err != nil || !matches
}

func (found *survey) owner(dir string) (string, bool) {
	module, isKnown := found.owners[dir]
	if !isKnown {
		module = found.nearestModule(dir)
		found.owners[dir] = module
	}
	return module, module != ""
}

func (found *survey) nearestModule(dir string) string {
	for {
		if found.exists(path.Join(dir, "go.mod")) {
			return dir
		}
		if dir == "." {
			return ""
		}
		dir = path.Dir(dir)
	}
}
