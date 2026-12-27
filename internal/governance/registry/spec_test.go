package registry

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
)

func TestIDs_NoDuplicates(t *testing.T) {
	t.Parallel()

	seen := make(map[string]bool)
	for _, id := range specIDs() {
		if seen[id] {
			t.Errorf("duplicate analyzer id %q", id)
		}
		seen[id] = true
	}
}

func TestDelegatedFormats(t *testing.T) {
	t.Parallel()

	if !slices.Contains(ConfigRules().DelegatedFormats, "dart-analyze-json") {
		t.Fatalf(
			"ConfigRules().DelegatedFormats = %v, want dart-analyze-json",
			ConfigRules().DelegatedFormats,
		)
	}
}

func TestConfigurableIDs(t *testing.T) {
	t.Parallel()

	listed := configurableIDs()
	for _, spec := range specs() {
		if got := slices.Contains(listed, spec.ID); got == spec.internal {
			t.Errorf("%q: listed = %v, internal flag = %v", spec.ID, got, spec.internal)
		}
	}
	for _, hidden := range []string{"delegated-command"} {
		if slices.Contains(listed, hidden) {
			t.Fatalf("configurableIDs() = %v, want %q hidden", listed, hidden)
		}
	}
}

func TestSpecs_ReminderRulesFitTheEdit(t *testing.T) {
	t.Parallel()

	strict := config.Defaults()
	strict.Preset = config.PresetStrict
	strict.ApplyPreset()
	raised := map[string]bool{}
	for _, rule := range strict.SeverityRules {
		for id := range rule.Analyzers {
			raised[id] = true
		}
	}
	found := 0
	var problems []string
	for _, spec := range specs() {
		if spec.Severity != "reminder" {
			continue
		}
		found++
		if spec.gate.Scope() != "commit" {
			problems = append(problems, fmt.Sprintf(
				"%s: scope = %q, want commit", spec.ID, spec.gate.Scope(),
			))
		}
		if spec.ReadsRepo {
			problems = append(problems, fmt.Sprintf("%s: ReadsRepo is true", spec.ID))
		}
		if raised[spec.ID] {
			problems = append(problems, fmt.Sprintf(
				"%s: listed in strictSeverities", spec.ID,
			))
		}
	}
	if found == 0 {
		t.Fatal("no analyzer is born reminder")
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		t.Fatalf("reminder rules do not fit the edit:\n%s", strings.Join(problems, "\n"))
	}
}

func TestSpecs_ReadsRepoMatchesTheSource(t *testing.T) {
	t.Parallel()

	readers := sourceRepoReaders(t)
	byID := map[string]entry{}
	for _, spec := range specs() {
		byID[spec.ID] = spec
	}
	var problems []string
	for id := range readers {
		spec, known := byID[id]
		if !known {
			problems = append(
				problems,
				fmt.Sprintf("%s calls RepoUnits but is not an analyzer", id),
			)
			continue
		}
		if !spec.ReadsRepo {
			problems = append(
				problems,
				fmt.Sprintf("%s calls RepoUnits but ReadsRepo is false", id),
			)
		}
	}
	for _, spec := range specs() {
		if spec.ReadsRepo && !readers[spec.ID] {
			problems = append(problems, fmt.Sprintf(
				"%s sets ReadsRepo but no package source calls RepoUnits", spec.ID,
			))
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		t.Fatalf("ReadsRepo marks differ from source:\n%s", strings.Join(problems, "\n"))
	}
}

func sourceRepoReaders(t *testing.T) map[string]bool {
	t.Helper()

	root := filepath.Join("..", "..", "analyzer")
	fset := token.NewFileSet()
	parsed := map[string][]*ast.File{}
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk analyzer sources: %v", err)
	}
	for _, path := range paths {
		parsedFile, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		dir := filepath.Dir(path)
		parsed[dir] = append(parsed[dir], parsedFile)
	}
	dirIDs := describeIDs(parsed)
	callerDirs := repoUnitCallers(parsed)
	readers := map[string]bool{}
	for dir := range callerDirs {
		for current := dir; strings.HasPrefix(current, root); current = filepath.Dir(current) {
			if ids := dirIDs[current]; len(ids) > 0 {
				for _, id := range ids {
					readers[id] = true
				}
				break
			}
			if filepath.Dir(current) == current {
				break
			}
		}
	}
	return readers
}

func describeIDs(parsed map[string][]*ast.File) map[string][]string {
	ids := map[string][]string{}
	for dir, files := range parsed {
		consts := stringConsts(files)
		for _, file := range files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Describe") {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					lit, ok := node.(*ast.CompositeLit)
					if !ok {
						return true
					}
					selector, ok := lit.Type.(*ast.SelectorExpr)
					if !ok || selector.Sel.Name != "Descriptor" {
						return true
					}
					for _, element := range lit.Elts {
						pair, ok := element.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, ok := pair.Key.(*ast.Ident)
						if !ok || key.Name != "ID" {
							continue
						}
						if id := descriptorID(pair.Value, consts); id != "" {
							ids[dir] = append(ids[dir], id)
						}
					}
					return true
				})
			}
		}
	}
	return ids
}

func stringConsts(files []*ast.File) map[string]string {
	consts := map[string]string{}
	for _, file := range files {
		collectConsts(file, consts)
	}
	return consts
}

func collectConsts(file *ast.File, consts map[string]string) {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			collectConstValues(valueSpec, consts)
		}
	}
}

func collectConstValues(spec *ast.ValueSpec, consts map[string]string) {
	for index, name := range spec.Names {
		if index >= len(spec.Values) {
			break
		}
		lit, ok := spec.Values[index].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		unquoted, err := strconv.Unquote(lit.Value)
		if err == nil {
			consts[name.Name] = unquoted
		}
	}
}

func descriptorID(expr ast.Expr, consts map[string]string) string {
	switch value := expr.(type) {
	case *ast.BasicLit:
		if value.Kind == token.STRING {
			if unquoted, err := strconv.Unquote(value.Value); err == nil {
				return unquoted
			}
		}
	case *ast.Ident:
		return consts[value.Name]
	}
	return ""
}

func repoUnitCallers(parsed map[string][]*ast.File) map[string]bool {
	callers := map[string]bool{}
	for dir, files := range parsed {
		for _, file := range files {
			ast.Inspect(file, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fun := call.Fun.(type) {
				case *ast.SelectorExpr:
					if fun.Sel.Name == "RepoUnits" || fun.Sel.Name == "RepoUnitsPartial" {
						callers[dir] = true
					}
				case *ast.Ident:
					if fun.Name == "RepoUnits" || fun.Name == "RepoUnitsPartial" {
						callers[dir] = true
					}
				}
				return true
			})
		}
	}
	return callers
}

func TestBuild_GatesAreOrdered(t *testing.T) {
	t.Parallel()

	spec := func(id string, gate Gate) entry {
		return viaDeps(pass.Descriptor{ID: id}, gate, func(Deps) pass.Analyzer { return nil })
	}
	table := []entry{
		spec("full", GateFullOnly), spec("static", GateStatic), spec("arch", GateArch),
		spec("lint", GateLint),
	}
	testCases := []struct {
		name    string
		maxGate Gate
		want    []string
	}{
		{name: "static", maxGate: GateStatic, want: []string{"static"}},
		{name: "arch", maxGate: GateArch, want: []string{"static", "arch"}},
		{name: "lint", maxGate: GateLint, want: []string{"static", "arch", "lint"}},
		{name: "full", maxGate: GateFullOnly, want: []string{"full", "static", "arch", "lint"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			built := build(table, Deps{}, testCase.maxGate)
			got := make([]string, len(built))
			for idx, analyzer := range built {
				got[idx] = analyzer.ID
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("built %v, want %v", got, testCase.want)
			}
		})
	}
}
