package jsrules

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func svelteConfig(files source.Provider, filePath string) (found config, isFound bool) {
	svelteNames := []string{
		"svelte.config.js", "svelte.config.mjs", "svelte.config.cjs",
		"svelte.config.ts", "svelte.config.mts", "svelte.config.cts",
	}
	viteNames := []string{
		"vite.config.js", "vite.config.mjs", "vite.config.ts",
		"vite.config.cjs", "vite.config.mts", "vite.config.cts",
	}
	for _, dir := range ancestors(filePath) {
		vite, hasVite := readFirst(files, dir, viteNames)
		found, isFound = readFirst(files, dir, svelteNames)
		// svelte-check asks Vite first, so options passed there replace the ones in svelte.config.
		if hasVite {
			return found, isFound && callsPluginBare(vite.raw)
		}
		if isFound {
			return found, true
		}
	}
	return config{}, false
}

func callsPluginBare(raw []byte) bool {
	text := string(raw)
	root := tsparse.Parse(text, core.ScriptKindTS)
	if tsparse.FirstError(root, text) != "" {
		return false
	}
	plugins := pluginNames(root.Statements.Nodes)
	isCalled, isUsedOtherwise := false, false
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		switch {
		case node.Kind == ast.KindImportDeclaration:
		case node.Kind == ast.KindCallExpression && len(node.Arguments()) == 0 &&
			plugins[dottedName(node.Expression())]:
			isCalled = true
		case node.Kind == ast.KindIdentifier && plugins[node.Text()]:
			isUsedOtherwise = true
		default:
			node.ForEachChild(visit)
		}
		return isUsedOtherwise
	}
	root.AsNode().ForEachChild(visit)
	return isCalled && !isUsedOtherwise
}

func pluginNames(statements []*ast.Node) map[string]bool {
	exports := map[string]string{
		"@sveltejs/kit/vite":           "sveltekit",
		"@sveltejs/vite-plugin-svelte": "svelte",
	}
	names := map[string]bool{}
	for _, statement := range statements {
		if statement.Kind != ast.KindImportDeclaration || statement.ImportClause() == nil {
			continue
		}
		plugin, isPlugin := exports[statement.ModuleSpecifier().Text()]
		named := statement.ImportClause().AsImportClause().NamedBindings
		if !isPlugin || named == nil || named.Kind != ast.KindNamedImports {
			continue
		}
		for _, element := range named.AsNamedImports().Elements.Nodes {
			imported := element.PropertyName()
			if imported == nil {
				imported = element.Name()
			}
			if imported.Text() == plugin {
				names[element.Name().Text()] = true
			}
		}
	}
	return names
}
