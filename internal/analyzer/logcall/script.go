package logcall

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isScriptLogCall(call syntax.Call) bool {
	if call.Receiver == "console" {
		return true
	}
	return isScriptLogger(call)
}

func isScriptLogger(call syntax.Call) bool {
	return isLoggerValue(call) && isScriptLogMethod(methodOf(call))
}

func isScriptLogMethod(name string) bool {
	switch name {
	case "log", "info", "warn", "error", "debug", "trace", "fatal":
		return true
	}
	return false
}

func isPythonLogCall(call syntax.Call) bool {
	if call.Receiver == "" && call.Package == "" && call.Via == "" {
		return call.Name == "print"
	}
	return isPythonLogger(call)
}

func isPythonLogger(call syntax.Call) bool {
	isLogger := call.Package == "logging" || isLoggerValue(call)
	return isLogger && isPythonLogMethod(methodOf(call))
}

func isPythonLogMethod(name string) bool {
	return slices.Contains([]string{
		"debug", "info", "warning", "warn", "error", "exception", "critical", "fatal", "log",
	}, name)
}
