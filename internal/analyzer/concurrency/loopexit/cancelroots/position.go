package cancelroots

import (
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (checker Checker) positions(
	path string, file *syntax.File, kind cancelType,
) []finding.Finding {
	var found []finding.Finding
	judge := func(name string, line int, params []syntax.ParamType) {
		index := misplaced(params, kind)
		if index < 0 {
			return
		}
		found = append(found, checker.position.At(
			path, line,
			kind.name+" is parameter "+strconv.Itoa(index+1)+" of "+name+", not the first",
			"make the "+kind.label+" the first parameter",
		))
	}
	for _, fn := range file.Functions {
		if !fn.Anonymous {
			judge(fn.Name, fn.Line, fn.ParamTypes)
		}
	}
	for _, signature := range file.Signatures {
		if !signature.Anonymous {
			judge(signature.Name, signature.Line, signature.ParamTypes)
		}
	}
	return found
}

func misplaced(params []syntax.ParamType, kind cancelType) int {
	for index, param := range params {
		if index == 0 || param.Name == "_" || param.Optional || !kind.matches(param.Type) {
			continue
		}
		if !kind.onlyLeading(params[:index]) &&
			!slices.ContainsFunc(params[:index], func(prior syntax.ParamType) bool {
				return kind.matches(prior.Type)
			}) {
			return index
		}
	}
	return -1
}
