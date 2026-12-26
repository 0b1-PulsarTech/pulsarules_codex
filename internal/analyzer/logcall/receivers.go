package logcall

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type fileScan struct {
	file      *syntax.File
	imported  map[string]bool
	factories []syntax.Call
}

func newFileScan(file *syntax.File) fileScan {
	scan := fileScan{file: file, imported: map[string]bool{}}
	for _, ref := range file.Refs {
		if ref.Name == "" {
			scan.imported[ref.Package] = true
		}
	}
	for _, call := range file.Calls {
		if call.Assign != "" && isLoggerFactory(call) {
			scan.factories = append(scan.factories, call)
		}
	}
	return scan
}

func (scan fileScan) imports(path string) bool { return scan.imported[path] }

func (scan fileScan) loggersAt(line int) map[string]bool {
	idx := slices.IndexFunc(scan.file.Functions, func(fn syntax.Function) bool {
		return fn.Line <= line && line <= fn.BodyEnd
	})
	if idx < 0 {
		return nil
	}
	fn := scan.file.Functions[idx]
	loggers := map[string]bool{}
	for _, factory := range scan.factories {
		if fn.Line <= factory.Line && factory.Line <= fn.BodyEnd {
			loggers[factory.Assign] = true
		}
	}
	return loggers
}

func isLoggerFactory(call syntax.Call) bool {
	switch call.Package {
	case slogPackage:
		return call.Name == "New" || call.Name == "Default" || call.Name == "With"
	case "log":
		return call.Name == "New"
	}
	return false
}

func endsWithLogger(name string) bool {
	words := identwords.SplitLiteralLower(name)
	return len(words) > 0 && slices.Contains([]string{"logger", "log"}, words[len(words)-1])
}

func isLoggerValue(call syntax.Call) bool {
	return isLoggerReceiver(call.Receiver, nil) || isLoggerChain(call.Via)
}

func isLoggerChain(via string) bool {
	steps := strings.Split(via, ".")
	return slices.ContainsFunc(steps[:len(steps)-1], func(step string) bool {
		return step == "slog" || step == "logging" || endsWithLogger(step)
	})
}

func methodOf(call syntax.Call) string {
	// An imported name keeps its export in the call name, as in "logger.info".
	name := cmp.Or(call.Name, call.Via)
	return name[strings.LastIndex(name, ".")+1:]
}
