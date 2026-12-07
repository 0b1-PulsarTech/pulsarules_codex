package cancelroots

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type rootSpec struct {
	qualifier   string
	name        string
	constructed bool
}

type rootSite struct {
	call        syntax.Call
	constructed bool
}

type cancelType struct {
	name      string
	label     string
	leading   []string
	roots     []rootSpec
	fresh     string
	freshHint string
	chained   func(file *syntax.File, owners []owner, site rootSite) bool
}

func cancelTypes() map[language.ID]cancelType {
	abort := cancelType{
		name:  "AbortSignal",
		label: "AbortSignal",
		roots: []rootSpec{
			{name: "AbortController", constructed: true},
			{qualifier: "AbortSignal", name: "timeout"},
		},
		fresh:     "a fresh AbortController or timeout is created where an AbortSignal parameter is in scope",
		freshHint: "chain it with AbortSignal.any([signal, ...]) or tag it with // detach: <why>",
		chained:   abortChained,
	}
	return map[language.ID]cancelType{
		language.Go: {
			name:    "context.Context",
			label:   "ctx",
			leading: []string{"testing.", "*testing."},
			roots: []rootSpec{
				{qualifier: "context", name: "Background"},
				{qualifier: "context", name: "TODO"},
			},
			fresh:     "a fresh root context is created where a ctx parameter is in scope",
			freshHint: "derive from ctx, use context.WithoutCancel(ctx) to detach, or tag it with // detach: <why>",
		},
		language.TypeScript: abort,
		language.JavaScript: abort,
		language.Svelte:     abort,
		language.Dart: {
			name:      "CancelToken",
			label:     "token",
			roots:     []rootSpec{{name: "CancelToken"}},
			fresh:     "a fresh CancelToken is created where a CancelToken parameter is in scope",
			freshHint: "build it from the parameter, pass the parameter down, or tag it with // detach: <why>",
			chained:   tokenChained,
		},
	}
}

func (kind cancelType) matches(text string) bool {
	return slices.ContainsFunc(strings.Split(text, "|"), func(part string) bool {
		return strings.TrimSuffix(strings.TrimSpace(part), "?") == kind.name
	})
}

func (kind cancelType) onlyLeading(params []syntax.ParamType) bool {
	return !slices.ContainsFunc(params, func(param syntax.ParamType) bool {
		return !slices.ContainsFunc(kind.leading, func(prefix string) bool {
			return strings.HasPrefix(param.Type, prefix)
		})
	})
}

func (kind cancelType) sites(file *syntax.File) []rootSite {
	var found []rootSite
	for _, spec := range kind.roots {
		if spec.constructed {
			for _, made := range file.Constructions {
				if made.Name == spec.name && made.Receiver == "" {
					found = append(found, rootSite{call: made, constructed: true})
				}
			}
			continue
		}
		for _, call := range file.Calls {
			if spec.matches(call) {
				found = append(found, rootSite{call: call})
			}
		}
	}
	return found
}

func (spec rootSpec) matches(call syntax.Call) bool {
	if call.Name != spec.name {
		return false
	}
	if spec.qualifier == "" {
		return call.Receiver == ""
	}
	return call.Package == spec.qualifier || call.Receiver == spec.qualifier
}
