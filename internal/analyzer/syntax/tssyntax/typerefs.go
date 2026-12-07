package tssyntax

import (
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
)

func moduleOf(file string) string {
	switch ext := path.Ext(file); ext {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".svelte":
		return strings.TrimSuffix(file, ext)
	}
	return file
}

func applyTypeRefs(file *syntax.File, from importSite) {
	file.PackagePath = moduleOf(from.file)
	for shape := range file.Shapes {
		for field := range file.Shapes[shape].Fields {
			from.refs(file.Shapes[shape].Fields[field].Refs)
		}
	}
	for flow := range file.TypeFlows {
		from.refs(file.TypeFlows[flow].Inputs)
		from.refs(file.TypeFlows[flow].Outputs)
		from.refs(file.TypeFlows[flow].Builds)
	}
}

func (from importSite) refs(refs []syntax.TypeRef) {
	for idx := range refs {
		refs[idx].Package = from.module(refs[idx].Package)
	}
}

func (from importSite) module(spec string) string {
	switch {
	case spec == "":
		return moduleOf(from.file)
	case isRelative(spec):
		return moduleOf(path.Join(from.dir, spec))
	}
	alias, ok := pathalias.Best(from.aliases, spec)
	if !ok || !alias.Usable() {
		return spec
	}
	resolved, _ := alias.Resolve(spec)
	return moduleOf(resolved)
}
