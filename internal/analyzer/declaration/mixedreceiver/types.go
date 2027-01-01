package mixedreceiver

import (
	"cmp"
	"maps"
	"path"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type typeKey struct{ dir, pkg, name string }

type method struct {
	file      string
	isChanged bool
	fn        syntax.Function
}

type declared map[typeKey]methods

type methods []method

func changedMethods(ctx *pass.Context, cfg settings) declared {
	found := declared{}
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if !fc.Generated && !fc.WithTestSupport(cfg.testSupport).IsTest &&
			!isGenerated(ctx, fc.Path) {
			found.add(file, fc.Path, true)
		}
		return nil
	})
	return found
}

func addUnchanged(ctx *pass.Context, cfg settings, found declared) {
	dirs := map[string]bool{}
	for key := range found {
		dirs[key.dir] = true
	}
	changed := map[string]bool{}
	for _, fc := range ctx.ChangedFiles {
		changed[filepath.ToSlash(fc.Path)] = true
	}
	for file := range ctx.RepoUnits(needs) {
		name := filepath.ToSlash(file.Path)
		// The folder is checked first: reading a header costs a file read.
		if changed[name] || !dirs[path.Dir(name)] || ctx.TestClassifier.IsTest(file.Path) ||
			cfg.testSupport.Match(name) || isGenerated(ctx, file.Path) {
			continue
		}
		kept := declared{}
		kept.add(file, file.Path, false)
		for key, list := range kept {
			if _, isWanted := found[key]; isWanted {
				found[key] = append(found[key], list...)
			}
		}
	}
}

func (found declared) add(file *syntax.File, name string, isChanged bool) {
	if file.Language != language.Go {
		return
	}
	for _, fn := range file.Functions {
		if fn.Kind != syntax.FuncMethod || fn.Class == "" {
			continue
		}
		key := typeKey{dir: path.Dir(filepath.ToSlash(name)), pkg: file.Package, name: fn.Class}
		found[key] = append(found[key], method{file: name, isChanged: isChanged, fn: fn})
	}
}

func isGenerated(ctx *pass.Context, file string) bool {
	if ctx.Sources == nil {
		return false
	}
	src, ok := ctx.Sources.Read(file)
	return !ok || lexer.IsGeneratedSource(src)
}

func sortedKeys(found declared) []typeKey {
	return slices.SortedFunc(maps.Keys(found), func(left, right typeKey) int {
		return cmp.Or(
			cmp.Compare(left.dir, right.dir), cmp.Compare(left.pkg, right.pkg),
			cmp.Compare(left.name, right.name),
		)
	})
}
