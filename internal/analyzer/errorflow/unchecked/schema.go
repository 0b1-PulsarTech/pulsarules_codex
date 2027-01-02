package unchecked

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	testSupport  pass.Globs
	partialNames []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.Strings(
			"partial_names",
			"methods documented to return a usable value beside their error",
			[]string{
				"Read", "ReadAt", "ReadFull", "ReadAtLeast", "ReadAll", "ReadFrom", "WriteTo",
				"Write", "WriteAt", "WriteString", "Copy", "CopyN", "CopyBuffer", "ReadString",
				"ReadBytes", "ReadSlice", "ReadLine", "Fprint", "Fprintf", "Fprintln", "ReadDir",
				"Readdir", "Readdirnames", "Peek", "Discard", "Seek", "Output", "CombinedOutput",
				"ParseInt", "ParseUint", "ParseFile", "ParseDir", "ParseExpr",
			},
			func(cfg *settings, value []string) { cfg.partialNames = value },
		),
	)
}
