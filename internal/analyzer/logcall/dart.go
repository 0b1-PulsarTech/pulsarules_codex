package logcall

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isDartLogCall(call syntax.Call) bool {
	if call.Receiver == "" && call.Via == "" {
		return slices.Contains([]string{"print", "debugPrint", "log"}, call.Name)
	}
	if call.Receiver == "stdout" || call.Receiver == "stderr" {
		return strings.HasPrefix(call.Name, "write")
	}
	return isDartLogger(call)
}

func isDartLogger(call syntax.Call) bool {
	return isDartLogMethod(call.Name) &&
		(isLoggerReceiver(call.Receiver, nil) || isLoggerChain(call.Via))
}

func isDartLogMethod(name string) bool {
	switch name {
	case "info", "warning", "severe", "shout", "fine", "finer", "finest", "config",
		"debug", "error", "warn", "trace", "fatal", "log":
		return true
	}
	return false
}
