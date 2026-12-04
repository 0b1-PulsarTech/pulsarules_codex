package secretlog

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isScriptLogCall(call syntax.Call) bool {
	if call.Receiver == "console" {
		return true
	}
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
	if call.Package == "logging" {
		return isPythonLogMethod(call.Name)
	}
	return isLoggerReceiver(call.Receiver, nil) && isPythonLogMethod(call.Name)
}

func isPythonLogMethod(name string) bool {
	return slices.Contains([]string{
		"debug", "info", "warning", "warn", "error", "exception", "critical", "fatal", "log",
	}, name)
}
