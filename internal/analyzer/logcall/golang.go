package logcall

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const slogPackage = "log/slog"

func (scan fileScan) isLogCall(call syntax.Call) bool {
	const logPackage = "log"
	if call.Package == logPackage {
		return true
	}
	if call.Package == "fmt" && slices.Contains(fmtWriters(), call.Name) {
		return true
	}
	return scan.isStructured(call) || (scan.imports(logPackage) && isLogMethod(call.Name) &&
		scan.isLogger(call))
}

func (scan fileScan) isStructured(call syntax.Call) bool {
	if !scan.imports(slogPackage) || !isSlogMethod(call.Name) {
		return false
	}
	return isLoggerChain(call.Via) || (call.Receiver != "" &&
		(call.Package == slogPackage || scan.isLogger(call)))
}

func (scan fileScan) isLogger(call syntax.Call) bool {
	return call.Receiver != "" && isLoggerReceiver(call.Receiver, scan.loggersAt(call.Line))
}

func fmtWriters() []string {
	return []string{"Print", "Printf", "Println", "Fprint", "Fprintf", "Fprintln"}
}

func isSlogMethod(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error", "DebugContext", "InfoContext", "WarnContext",
		"ErrorContext", "Log", "LogAttrs":
		return true
	}
	return false
}

func isLogMethod(name string) bool {
	switch name {
	case "Print", "Printf", "Println", "Fatal", "Fatalf", "Fatalln", "Panic", "Panicf", "Panicln":
		return true
	}
	return false
}

func isLoggerReceiver(receiver string, loggers map[string]bool) bool {
	if _, member, isSelector := strings.Cut(receiver, "."); isSelector {
		return endsWithLogger(member[strings.LastIndex(member, ".")+1:])
	}
	return loggers[receiver] || endsWithLogger(receiver)
}
