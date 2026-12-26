package errortypes

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func IsErrorType(name string, names map[string]bool) bool {
	return isErrorSuffix(name) || names[name]
}

func ErrorTypeNames(files []*syntax.File) map[string]bool {
	classes := make(map[string][][]string)
	for _, file := range files {
		for _, class := range file.Classes {
			classes[class.Name] = append(classes[class.Name], class.Supers)
		}
	}
	names := seedErrorSuffixes(classes)
	for grew := true; grew; {
		grew = false
		for name, declarations := range classes {
			if names[name] || !allReach(declarations, names) {
				continue
			}
			names[name] = true
			grew = true
		}
	}
	return names
}

func seedErrorSuffixes(classes map[string][][]string) map[string]bool {
	names := make(map[string]bool)
	for name, declarations := range classes {
		if isErrorSuffix(name) {
			names[name] = true
		}
		for _, supers := range declarations {
			for _, parent := range supers {
				if isErrorSuffix(parent) {
					names[parent] = true
				}
			}
		}
	}
	return names
}

func allReach(declarations [][]string, names map[string]bool) bool {
	if len(declarations) == 0 {
		return false
	}
	for _, supers := range declarations {
		if !AnyIn(names, supers) {
			return false
		}
	}
	return true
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
