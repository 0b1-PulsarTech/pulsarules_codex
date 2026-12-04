package cliexit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	exitCall struct{ pkg, recv, name, display string }

	exits []exitCall
)

func vocabularies() map[language.ID]exits {
	nodeExits := exits{{recv: "process", name: "exit", display: "process.exit"}}

	return map[language.ID]exits{
		language.Go: {
			{pkg: "os", name: "Exit", display: "os.Exit"},
			{pkg: "syscall", name: "Exit", display: "syscall.Exit"},
		},
		language.Python: {
			{pkg: "sys", name: "exit", display: "sys.exit"},
			{pkg: "os", name: "_exit", display: "os._exit"},
		},
		language.TypeScript: nodeExits,
		language.JavaScript: nodeExits,
		language.Svelte:     nodeExits,
		language.Dart:       {{pkg: "dart:io", name: "exit", display: "exit"}},
	}
}

func (known exits) nameOf(call syntax.Call) string {
	for _, exit := range known {
		sameTarget := call.Package == exit.pkg && (exit.pkg != "" || call.Receiver == exit.recv)
		if sameTarget && call.Name == exit.name {
			return exit.display
		}
	}
	return ""
}
