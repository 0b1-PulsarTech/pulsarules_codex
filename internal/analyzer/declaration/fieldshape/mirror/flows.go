package mirror

import (
	"iter"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Flows struct {
	linked map[[2]syntax.TypeRef]bool
	ports  map[syntax.TypeRef]bool
}

func NewFlows(files iter.Seq[*syntax.File], wanted map[syntax.TypeRef]bool) *Flows {
	index := &Flows{linked: map[[2]syntax.TypeRef]bool{}, ports: map[syntax.TypeRef]bool{}}
	for file := range files {
		for _, flow := range file.TypeFlows {
			index.add(file.PackagePath, flow, wanted)
		}
	}
	return index
}

func known(refs []syntax.TypeRef, wanted map[syntax.TypeRef]bool) []syntax.TypeRef {
	return slices.DeleteFunc(slices.Clone(refs), func(ref syntax.TypeRef) bool {
		return !wanted[ref]
	})
}

func (index *Flows) add(home string, flow syntax.TypeFlow, wanted map[syntax.TypeRef]bool) {
	inputs, outputs := known(flow.Inputs, wanted), known(flow.Outputs, wanted)
	builds := known(flow.Builds, wanted)
	for _, input := range inputs {
		for _, output := range outputs {
			index.link(input, output)
		}
	}
	for _, built := range builds {
		for _, seen := range slices.Concat(inputs, outputs) {
			index.link(seen, built)
		}
	}
	if !flow.Port {
		return
	}
	for _, ref := range slices.Concat(inputs, outputs) {
		if ref.Package == home {
			index.ports[ref] = true
		}
	}
}

func (index *Flows) link(first, second syntax.TypeRef) {
	if first == second {
		return
	}
	index.linked[[2]syntax.TypeRef{first, second}] = true
	index.linked[[2]syntax.TypeRef{second, first}] = true
}

func (index *Flows) Converted(first, second syntax.TypeRef) bool {
	return index != nil && index.linked[[2]syntax.TypeRef{first, second}]
}

func (index *Flows) Port(first, second syntax.TypeRef) bool {
	return index != nil && (index.ports[first] || index.ports[second])
}
