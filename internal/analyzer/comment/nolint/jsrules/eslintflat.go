package jsrules

import (
	"path"
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig/langconfig"
)

type flatEntry struct {
	// resets marks content that cannot be read and may turn any rule on.
	resets, isScoped bool
	isOff            map[string]bool
}

type flatReader struct {
	module  jsModule
	entries []flatEntry
}

func flatLookup(found config) Lookup {
	if slices.Contains([]string{".ts", ".mts", ".cts"}, path.Ext(found.path)) {
		return unproven
	}
	module, isReadable := parseModule(found.raw)
	if !isReadable {
		return unproven
	}
	reader := &flatReader{module: module}
	reader.add(module.exported, 0)
	return func(rule string) string {
		if reader.isOff(rule) {
			return found.path
		}
		return ""
	}
}

func (reader *flatReader) isOff(rule string) bool {
	isOff := false
	for _, entry := range reader.entries {
		if entry.resets {
			isOff = false
		}
		level, isSet := entry.isOff[rule]
		switch {
		case !isSet:
		case !level:
			isOff = false
		case !entry.isScoped:
			isOff = true
		}
	}
	return isOff
}

func (reader *flatReader) add(node *ast.Node, depth int) {
	node = reader.module.resolve(node)
	switch {
	case node == nil || depth > maxDepth:
		reader.reset()
	case node.Kind == ast.KindSpreadElement:
		reader.add(node.Expression(), depth+1)
	case node.Kind == ast.KindArrayLiteralExpression:
		for _, element := range node.Elements() {
			reader.add(element, depth+1)
		}
	case node.Kind == ast.KindObjectLiteralExpression:
		reader.entries = append(reader.entries, reader.entry(node))
	case node.Kind == ast.KindCallExpression:
		reader.addCall(node, depth)
	default:
		reader.reset()
	}
}

func (reader *flatReader) reset() {
	reader.entries = append(reader.entries, flatEntry{resets: true})
}

func (reader *flatReader) addCall(call *ast.Node, depth int) {
	callee := dottedName(call.Expression())
	switch {
	case reader.module.bindings[callee] != nil:
		reader.reset()
	case callee == "defineConfig" || callee == "tseslint.config":
		for _, argument := range call.Arguments() {
			reader.add(argument, depth+1)
		}
	case callee != "globalIgnores":
		reader.reset()
	}
}

func (reader *flatReader) entry(object *ast.Node) flatEntry {
	entry := flatEntry{isOff: map[string]bool{}}
	for _, property := range object.AsObjectLiteralExpression().Properties.Nodes {
		name, isNamed := propertyName(property)
		if !isNamed {
			// A spread may bring rules, and a files list that narrows the entry.
			entry.resets, entry.isScoped = true, true
			clear(entry.isOff)
			continue
		}
		switch name {
		case "extends":
			entry.resets = true
		case "rules":
			reader.addRules(&entry, propertyValue(property))
		case "name", "plugins", "settings", "language", "languageOptions",
			"linterOptions", "processor":
		default:
			// files, ignores, basePath or a key not known here may narrow the entry.
			entry.isScoped = true
		}
	}
	return entry
}

func (reader *flatReader) addRules(entry *flatEntry, node *ast.Node) {
	rules := reader.module.resolve(node)
	if rules == nil || rules.Kind != ast.KindObjectLiteralExpression {
		entry.resets = true
		return
	}
	for _, property := range rules.AsObjectLiteralExpression().Properties.Nodes {
		name, isNamed := propertyName(property)
		if !isNamed {
			entry.resets = true
			clear(entry.isOff)
			continue
		}
		entry.isOff[name] = reader.isOffValue(propertyValue(property))
	}
}

func (reader *flatReader) isOffValue(node *ast.Node) bool {
	value := reader.module.resolve(node)
	if value != nil && value.Kind == ast.KindArrayLiteralExpression && len(value.Elements()) > 0 {
		value = reader.module.resolve(value.Elements()[0])
	}
	if value == nil || value.Kind == ast.KindIdentifier {
		return false
	}
	text, isLiteral := literalText(value)
	return isLiteral && langconfig.ESLintSeverityName(text) == string(severityOff)
}
