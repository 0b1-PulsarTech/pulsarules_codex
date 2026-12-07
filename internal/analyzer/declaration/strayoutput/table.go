package strayoutput

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func calleeTable() map[language.ID][]string {
	script := []string{"console.log", "console.debug", "debugger"}
	return map[language.ID][]string{
		language.Go:         {"fmt.Print", "fmt.Printf", "fmt.Println", "print", "println"},
		language.Python:     {"print"},
		language.Dart:       {"print", "debugPrint", "debugger", "dart:developer.debugger"},
		language.TypeScript: script,
		language.JavaScript: script,
		language.Svelte:     script,
	}
}

func calleeOf(call syntax.Call) string {
	qualifier := cmp.Or(call.Package, call.Receiver)
	if qualifier == "" {
		return call.Name
	}
	return qualifier + "." + call.Name
}

func isStray(callees []string, call syntax.Call) bool {
	if !slices.Contains(callees, calleeOf(call)) {
		return false
	}
	return !slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool { return arg.Key == "file" })
}
