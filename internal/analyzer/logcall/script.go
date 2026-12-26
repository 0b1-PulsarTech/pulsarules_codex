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
	return isLoggerReceiver(call.Receiver, nil) && isScriptLogMethod(call.Name)
}

func isScriptLogMethod(name string) bool {
	switch name {
	case "log", "info", "warn", "error", "debug", "trace", "fatal":
		return true
	}
	return false
}

func isPythonLogCall(call syntax.Call) bool {
	if call.Receiver == "" && call.Package == "" {
		return call.Name == "print"
	}
	return isPythonLogger(call)
}

func isPythonLogger(call syntax.Call) bool {
	isLogger := call.Package == "logging" || isLoggerReceiver(call.Receiver, nil)
	return isLogger && isPythonLogMethod(call.Name)
}

func isPythonLogMethod(name string) bool {
	return slices.Contains([]string{
		"debug", "info", "warning", "warn", "error", "exception", "critical", "fatal", "log",
	}, name)
}
