package typeescape

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type rule struct {
	opaque   string
	casts    bool
	decoders []string
	globals  []string
	inputs   []string
}

func ruleTable() map[language.ID]rule {
	script := rule{
		opaque: "unknown", casts: true,
		decoders: []string{
			"JSON.parse(",
			".json()",
			".target",
			".currentTarget",
			"getElementById(",
			"querySelector(",
			"performance.",
			"document.",
		},
		globals: []string{"window", "navigator", "document", "globalThis"},
		inputs:  []string{"unknown", "Record<string,unknown>"},
	}
	return map[language.ID]rule{
		language.Go: {opaque: "a named type"},
		language.Python: {
			opaque:   "object",
			casts:    true,
			decoders: []string{"json.loads(", ".json()"},
		},
		language.Dart: {
			opaque:   "Object?",
			casts:    true,
			decoders: []string{"jsonDecode(", "json.decode("},
			inputs: []string{
				"Object?", "dynamic", "Map<String,Object?>", "Map<String,dynamic>", "List<Object?>",
			},
		},
		language.TypeScript: script,
		language.JavaScript: script,
		language.Svelte:     script,
	}
}
