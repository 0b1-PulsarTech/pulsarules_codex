package typeflows

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type funcSite struct {
	decl, fn, owner *ast.Node
	name            string
}

func (site funcSite) isConstructor() bool { return site.fn.Kind == ast.KindConstructor }

func (site funcSite) hasReceiver() bool {
	return site.owner != nil && !site.isConstructor() &&
		!ast.HasSyntacticModifier(site.decl, ast.ModifierFlagsStatic)
}

func (found *collector) function(site funcSite) {
	if site.fn.Body() == nil {
		return
	}
	name := site.name
	var typeParams []*ast.Node
	if site.owner != nil {
		name = site.owner.Name().Text() + "." + name
		typeParams = site.owner.TypeParameters()
	}
	scope := found.scope.With(slices.Concat(typeParams, site.fn.TypeParameters()))
	flow := syntax.TypeFlow{Func: name, Line: found.scope.Line(site.decl)}
	if site.hasReceiver() {
		flow.Inputs = []syntax.TypeRef{{Name: site.owner.Name().Text()}}
	}
	flow.Inputs = merge(flow.Inputs, scope.Refs(paramTypes(site.fn)...))
	flow.Outputs = scope.Refs(site.fn.Type())
	if site.isConstructor() {
		flow.Builds = []syntax.TypeRef{{Name: site.owner.Name().Text()}}
	}
	flow.Builds = merge(flow.Builds, builds(scope, site.fn.Body()))
	found.add(flow)
}

func (found *collector) add(flow syntax.TypeFlow) {
	if len(flow.Inputs)+len(flow.Outputs)+len(flow.Builds) > 0 {
		found.flows = append(found.flows, flow)
	}
}

func merge(refs, more []syntax.TypeRef) []syntax.TypeRef {
	for _, ref := range more {
		if !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	return refs
}
