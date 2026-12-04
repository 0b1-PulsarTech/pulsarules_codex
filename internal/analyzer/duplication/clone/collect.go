package clone

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type site struct {
	file string
	dir  string
	name string
	line int
	ref  string
}

type group struct {
	sites []site
}

type groupKey struct {
	lang language.ID
	hash string
}

func (item group) packages() []string {
	dirs := make([]string, 0, len(item.sites))
	for _, found := range item.sites {
		if !slices.Contains(dirs, found.dir) {
			dirs = append(dirs, found.dir)
		}
	}
	slices.Sort(dirs)
	return dirs
}

func (item group) others(self site) []string {
	var rows []string
	for _, found := range item.sites {
		if found != self {
			rows = append(rows, found.ref)
		}
	}
	return rows
}

func isSkippedName(name string) bool {
	return slices.Contains([]string{"Error", "String", "main", "init"}, name)
}

func collect(ctx *pass.Context, minStatements int, allowed []string) []group {
	byKey := map[groupKey]*group{}
	var order []groupKey
	for file := range ctx.RepoUnits(syntax.CapFunctions | syntax.CapFingerprint) {
		if !isCandidateFile(ctx, file.Path) {
			continue
		}
		for _, fn := range file.Functions {
			if !isCandidate(fn, minStatements, allowed) {
				continue
			}
			key := groupKey{lang: file.Language, hash: fn.Fingerprint}
			if byKey[key] == nil {
				byKey[key] = &group{}
				order = append(order, key)
			}
			byKey[key].sites = append(byKey[key].sites, site{
				file: file.Path, dir: path.Dir(file.Path), name: fn.Name, line: fn.Line,
				ref: fmt.Sprintf("%s:%d", file.Path, fn.Line),
			})
		}
	}
	groups := make([]group, 0, len(order))
	for _, key := range order {
		item := *byKey[key]
		slices.SortFunc(item.sites, func(left, right site) int {
			return strings.Compare(left.ref, right.ref)
		})
		groups = append(groups, item)
	}
	return groups
}

func isCandidate(fn syntax.Function, minStatements int, allowed []string) bool {
	return fn.Fingerprint != "" && !isSkippedName(fn.Name) &&
		!slices.Contains(allowed, fn.Name) && fn.Statements >= minStatements
}

func isCandidateFile(ctx *pass.Context, file string) bool {
	if ctx.TestClassifier.IsTest(file) || slices.Contains(strings.Split(file, "/"), "vendor") {
		return false
	}
	src, ok := ctx.Sources.Read(file)
	return ok && !lexer.IsGeneratedSource(src)
}
