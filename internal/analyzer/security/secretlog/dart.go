package secretlog

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func logPredicate(file *syntax.File) (func(syntax.Call) bool, bool) {
	switch file.Language {
	case language.Go:
		return newFileScan(file).isLogCall, true
	case language.Dart:
		return isDartLogCall, true
	case language.Python:
		return isPythonLogCall, true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return isScriptLogCall, true
	}
	return nil, false
}

func isDartLogCall(call syntax.Call) bool {
	if call.Receiver == "" {
		return slices.Contains([]string{"print", "debugPrint", "log"}, call.Name)
	}
	if call.Receiver == "stdout" || call.Receiver == "stderr" {
		return strings.HasPrefix(call.Name, "write")
	}
	return isLoggerReceiver(call.Receiver, nil) && isDartLogMethod(call.Name)
}

func isDartLogMethod(name string) bool {
	switch name {
	case "info", "warning", "severe", "shout", "fine", "finer", "finest", "config",
		"debug", "error", "warn", "trace", "fatal", "log":
		return true
	}
	return false
}
