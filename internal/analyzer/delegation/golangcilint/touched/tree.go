package touched

import (
	"go/build"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type nameSet map[string]bool

func (names nameSet) add(name string) { names[name] = true }

func (names nameSet) sorted() []string { return sortedKeys(names) }

func sortedKeys[Value any](index map[string]Value) []string {
	return slices.Sorted(maps.Keys(index))
}

func buildContext(configPath string) build.Context {
	tagged := build.Default
	var config struct {
		Run struct {
			BuildTags []string `yaml:"build-tags"`
		} `yaml:"run"`
	}
	//nolint:gosec // configPath comes from the project's configured linter file.
	content, err := os.ReadFile(configPath)
	if err == nil && safeyaml.Unmarshal(content, &config) == nil {
		tagged.BuildTags = config.Run.BuildTags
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

func (found *survey) builds(name string) bool {
	matches, err := found.build.MatchFile(found.abs(path.Dir(name)), path.Base(name))
	// A file too broken to read its header is left to the linter, which reports why.
	return err != nil || matches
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

func (found *survey) importPath(dir string) string {
	owner, _ := found.owner(dir)
	src, err := os.ReadFile(found.abs(owner, "go.mod"))
	if err != nil {
		return ""
	}
	module := gomod.ModulePath(src)
	if module == "" || owner == dir {
		return module
	}
	return path.Join(module, strings.TrimPrefix(dir, owner+"/"))
}
