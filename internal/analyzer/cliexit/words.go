package cliexit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	exitCall struct{ pkg, name, display string }

	exits []exitCall
)

func vocabulary(lang language.ID) (exits, bool) {
	if lang == language.Go {
		return exits{
			{pkg: "os", name: "Exit", display: "os.Exit"},
			{pkg: "syscall", name: "Exit", display: "syscall.Exit"},
		}, true
	}
	return nil, false
}

func (known exits) nameOf(call syntax.Call) string {
	for _, exit := range known {
		if call.Package == exit.pkg && call.Name == exit.name {
			return exit.display
		}
	}
	return ""
}
