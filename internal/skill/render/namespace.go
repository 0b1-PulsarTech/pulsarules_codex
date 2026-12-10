package render

import (
	"fmt"
	"io/fs"
	"text/template"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
)

func topTemplates() []string {
	return []string{
		"SKILL.md.tmpl", "WORKFLOW.md.tmpl", "router.md.tmpl",
		"SKILL.mdc.tmpl", "router.mdc.tmpl", "SUBAGENT.tmpl",
	}
}

func funcs() template.FuncMap {
	return template.FuncMap{
		"inc":          func(value int) int { return value + 1 },
		"emojiAnchors": emoji.AnchorsText,
	}
}

func buildNamespace(templates fs.FS, funcMap template.FuncMap) (*template.Template, error) {
	base := template.New("base").Option("missingkey=error").Funcs(funcMap)
	if _, err := base.ParseFS(templates, "skills/parts.tmpl"); err != nil {
		return nil, fmt.Errorf("parse parts.tmpl: %w", err)
	}
	for _, name := range topTemplates() {
		if _, err := base.ParseFS(templates, "skills/"+name); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
	}
	return base, nil
}
