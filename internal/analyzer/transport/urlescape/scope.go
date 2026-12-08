package urlescape

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/urlescape/splice"
)

type valueScope struct {
	file *syntax.File
}

func newScope(file *syntax.File) valueScope { return valueScope{file: file} }

func (scope valueScope) exemptAt(line int) func(splice.Part) bool {
	return func(part splice.Part) bool { return scope.exempt(part.Text, line) }
}

func (scope valueScope) exempt(text string, line int) bool {
	text = strings.TrimSpace(text)
	if text == "" || isNumber(text) || scope.constant(text) {
		return true
	}
	if !isName(strings.ReplaceAll(text, ".", "")) {
		return true
	}
	if dot := strings.LastIndexByte(text, '.'); dot >= 0 {
		return scope.fieldSafe(text[dot+1:])
	}
	return scope.paramSafe(text, line)
}

func (scope valueScope) constant(name string) bool {
	return slices.ContainsFunc(scope.file.Constants, func(constant syntax.Constant) bool {
		return constant.Name == name
	})
}

func (scope valueScope) paramSafe(name string, line int) bool {
	var inner *syntax.Function
	for idx := range scope.file.Functions {
		fn := &scope.file.Functions[idx]
		if fn.Line <= line && line <= fn.BodyEnd && (inner == nil || fn.Line >= inner.Line) {
			inner = fn
		}
	}
	if inner == nil {
		return false
	}
	return slices.ContainsFunc(inner.ParamTypes, func(param syntax.ParamType) bool {
		return param.Name == name && slices.Contains(safeTypes(), param.Type)
	})
}

func (scope valueScope) fieldSafe(name string) bool {
	known := false
	for _, shape := range scope.file.Shapes {
		for _, field := range shape.Fields {
			if field.Name != name {
				continue
			}
			if !slices.Contains(safeTypes(), field.Type) {
				return false
			}
			known = true
		}
	}
	return known
}

func isNumber(text string) bool {
	return text != "" && strings.Trim(text, "0123456789.") == ""
}

func isName(text string) bool {
	return text != "" &&
		strings.Trim(text, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_$") == ""
}
