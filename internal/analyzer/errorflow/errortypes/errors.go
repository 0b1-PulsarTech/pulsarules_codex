package errortypes

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func IsErrorType(name string, names map[string]bool) bool {
	if isError, known := names[name]; known {
		return isError
	}
	return isErrorSuffix(name)
}

func ErrorTypeNames(files []*syntax.File) map[string]bool {
	classes := make(map[string][][]string)
	for _, file := range files {
		for _, class := range file.Classes {
			classes[class.Name] = append(classes[class.Name], class.Supers)
		}
	}
	names := make(map[string]bool, len(classes))
	for name := range classes {
		if isErrorSuffix(name) {
			// A false entry overrides the suffix rule for a project class.
			names[name] = false
		}
	}
	for grew := true; grew; {
		grew = false
		for name, declarations := range classes {
			if names[name] || !classShouldBeError(name, declarations, names) {
				continue
			}
			names[name] = true
			grew = true
		}
	}
	return names
}

func classShouldBeError(name string, declarations [][]string, names map[string]bool) bool {
	if isErrorSuffix(name) {
		return hasBareDeclaration(declarations) || anyDeclarationReaches(declarations, names)
	}
	return allReach(declarations, names)
}

func hasBareDeclaration(declarations [][]string) bool {
	for _, supers := range declarations {
		if len(supers) == 0 {
			return true
		}
	}
	return false
}

func anyDeclarationReaches(declarations [][]string, names map[string]bool) bool {
	for _, supers := range declarations {
		if anyErrorParent(supers, names) {
			return true
		}
	}
	return false
}

func allReach(declarations [][]string, names map[string]bool) bool {
	if len(declarations) == 0 {
		return false
	}
	for _, supers := range declarations {
		if !anyErrorParent(supers, names) {
			return false
		}
	}
	return true
}

func anyErrorParent(parents []string, names map[string]bool) bool {
	for _, parent := range parents {
		if IsErrorType(parent, names) {
			return true
		}
	}
	return false
}

func isErrorSuffix(name string) bool {
	const (
		errorSuffix     = "Error"
		exceptionSuffix = "Exception"
		failureSuffix   = "Failure"
	)
	return strings.HasSuffix(name, errorSuffix) ||
		strings.HasSuffix(name, exceptionSuffix) ||
		strings.HasSuffix(name, failureSuffix)
}
