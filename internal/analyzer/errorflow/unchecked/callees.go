package unchecked

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/errortypes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	calleeKey struct {
		lang  language.ID
		name  string
		count int
	}

	declared struct {
		pkg string
		// kind stays empty on an interface method, which has no body to judge.
		kind     syntax.FunctionKind
		results  []syntax.Result
		outcomes []failures.Outcome
	}

	calleeIndex map[calleeKey][]declared
)

func indexCallees(ctx *pass.Context, cfg settings) calleeIndex {
	index := calleeIndex{}
	add := func(lang language.ID, name string, found declared) {
		key := calleeKey{lang, name, len(found.results)}
		index[key] = append(index[key], found)
	}
	for file := range ctx.RepoUnits(syntax.CapResults | syntax.CapFunctions) {
		// A test double says nothing about what production code returns.
		change := pass.FileChange{Path: file.Path, IsTest: ctx.TestClassifier.IsTest(file.Path)}
		if change.WithTestSupport(cfg.testSupport).IsTest {
			continue
		}
		for _, fn := range file.Functions {
			if fn.Kind == syntax.FuncFunction || fn.Kind == syntax.FuncMethod {
				add(file.Language, fn.Name, declared{
					pkg: file.PackagePath, kind: fn.Kind,
					results: fn.Results, outcomes: fn.Outcomes,
				})
			}
		}
		for _, contract := range file.Contracts {
			add(file.Language, contract.Name, declared{results: contract.Results})
		}
	}
	return index
}

func (index calleeIndex) namesakes(file *syntax.File, use failures.EarlyUse) []declared {
	all := index[calleeKey{file.Language, use.Name, use.Count}]
	if hasReceiver(use) {
		isFunction := func(found declared) bool { return found.kind == syntax.FuncFunction }
		return slices.DeleteFunc(slices.Clone(all), isFunction)
	}
	pkg := use.Package
	if pkg == "" {
		pkg = file.PackagePath
	}
	isElsewhere := func(found declared) bool {
		return found.kind != syntax.FuncFunction || found.pkg != pkg
	}
	return slices.DeleteFunc(slices.Clone(all), isElsewhere)
}

func (found declared) endsInError() bool {
	if len(found.results) == 0 {
		return false
	}
	name := strings.TrimLeft(found.results[len(found.results)-1].Type, "*")
	// A slice, a map or a function type holds errors without being one.
	if strings.ContainsAny(name, "[]( ") {
		return false
	}
	if _, after, isQualified := strings.Cut(name, "."); isQualified {
		name = after
	}
	return name == "error" || errortypes.IsErrorType(name, nil)
}
