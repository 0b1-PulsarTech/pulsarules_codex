package shapes

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type framework struct {
	shape bool
	wire  bool
}

func (qual *Qualifier) frameworkOf(class *ts.Node) framework {
	found := framework{}
	for _, text := range qual.decoratorTexts(class) {
		found = merge(found, classifyDecorator(qual.resolve(parts(text)).ref))
	}
	for _, item := range basesOf(qual.lang, qual.source, class) {
		if !item.keyword {
			found = merge(found, classifyBase(qual.resolve(parts(item.node.Text(qual.source))).ref))
		}
	}
	return found
}

func merge(left, right framework) framework {
	return framework{shape: left.shape || right.shape, wire: left.wire || right.wire}
}

func classifyDecorator(ref syntax.TypeRef) framework {
	root, _, _ := strings.Cut(ref.Package, ".")
	switch {
	case ref.Package == "dataclasses" && ref.Name == "dataclass":
		return framework{shape: true}
	case ref.Package == "pydantic.dataclasses" && ref.Name == "dataclass":
		return framework{shape: true, wire: true}
	case root == "attr" || root == "attrs":
		return framework{shape: isAttrsDecorator(ref.Name)}
	}
	return framework{}
}

func isAttrsDecorator(name string) bool {
	switch name {
	case "s", "attrs", "attributes", "define", "frozen", "mutable", "dataclass":
		return true
	}
	return false
}

func classifyBase(ref syntax.TypeRef) framework {
	root, _, _ := strings.Cut(ref.Package, ".")
	switch {
	case root == "pydantic" || root == "pydantic_settings":
		isModel := ref.Name == "BaseModel" || ref.Name == "BaseSettings" || ref.Name == "RootModel"
		return framework{shape: isModel, wire: isModel}
	case (ref.Package == "typing" || ref.Package == "typing_extensions") && ref.Name == "NamedTuple":
		return framework{shape: true}
	case (ref.Package == "typing" || ref.Package == "typing_extensions") && ref.Name == "TypedDict":
		return framework{shape: true, wire: true}
	}
	return framework{}
}
