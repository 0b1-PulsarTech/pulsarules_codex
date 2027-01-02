package agents

import (
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
)

func goStyle() digest.Selection { return digest.Selection{IDs: []string{"go-style"}} }

func fakeTemplates() fstest.MapFS {
	return fstest.MapFS{
		"docs/AGENTS.md.tmpl": {Data: []byte(`# AGENTS.md - {{.ProjectName}}

<!-- Installed by pulsarules_cli -->

<!-- pulsarules:project begin -->
{{.Section}}<!-- pulsarules:project end -->

## Mandatory routing contract

{{.Contract}}

## Rules digest

{{.Digest}}
## Available skills
{{- range .Skills}}
- ` + "`{{.ID}}`" + ` - {{.Description}}
{{- end}}
`)},
		"hooks/contract.txt":      {Data: []byte("routing contract text.\n")},
		"hooks/contract-tail.txt": {Data: []byte("commit tail text.\n")},
	}
}
