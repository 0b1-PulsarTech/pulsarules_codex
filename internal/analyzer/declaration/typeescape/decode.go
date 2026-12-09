package typeescape

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (judge rule) isNarrowing(file *syntax.File, escape syntax.TypeEscape) bool {
	if escape.Guard != syntax.GuardNone {
		return true
	}
	operand := strings.TrimSpace(escape.Operand)
	if slices.Contains(judge.globals, operand) {
		return true
	}
	isDecoded := slices.ContainsFunc(judge.decoders, func(marker string) bool {
		return strings.Contains(operand, marker)
	})
	return isDecoded || isKeyRead(operand) || judge.takesOpaque(file, escape.Line)
}

func isKeyRead(operand string) bool {
	operand = strings.TrimSuffix(strings.TrimSuffix(operand, "!"), "?")
	return strings.HasSuffix(operand, "']") || strings.HasSuffix(operand, `"]`)
}

func (judge rule) takesOpaque(file *syntax.File, line int) bool {
	var inner *syntax.Function
	for idx := range file.Functions {
		fn := &file.Functions[idx]
		if fn.Line <= line && line <= fn.BodyEnd && (inner == nil || fn.Line >= inner.Line) {
			inner = fn
		}
	}
	if inner == nil {
		return false
	}
	return slices.ContainsFunc(inner.ParamTypes, func(param syntax.ParamType) bool {
		return slices.Contains(judge.inputs, strings.ReplaceAll(param.Type, " ", ""))
	})
}
