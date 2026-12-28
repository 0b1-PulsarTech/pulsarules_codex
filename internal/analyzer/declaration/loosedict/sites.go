package loosedict

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type site struct {
	line int
	text string
}

func (shape shape) sites(file *syntax.File, cfg settings) []site {
	var found []site
	if cfg.judges(shapeField) {
		found = append(found, shape.fieldSites(file)...)
	}
	if cfg.judges(shapeType) {
		found = append(found, shape.typeSites(file)...)
	}
	if cfg.judges(shapeMethod) {
		found = append(found, shape.methodSites(file)...)
	}
	return found
}

func (shape shape) fieldSites(file *syntax.File) []site {
	var found []site
	for _, item := range file.Shapes {
		if !isOpenType(file, item.Name) {
			continue
		}
		for _, field := range item.Fields {
			loose := shape.firstLooseText([]string{field.Type})
			if loose == "" || field.Embedded || !isOpenField(file, field) {
				continue
			}
			found = append(found, site{
				field.Line, "field " + item.Name + "." + field.Name + " holds " + clip(loose),
			})
		}
	}
	return found
}

func (shape shape) typeSites(file *syntax.File) []site {
	var found []site
	for _, name := range file.Names {
		loose := shape.firstLooseText([]string{name.Target})
		if loose != "" && name.Exported && !name.Local {
			found = append(found, site{
				name.Line, "type " + name.Name + " stands for " + clip(loose),
			})
		}
	}
	return found
}

func (shape shape) methodSites(file *syntax.File) []site {
	var found []site
	for _, method := range file.Contracts {
		texts := make([]string, 0, len(method.ParamTypes)+len(method.Results)+1)
		for _, param := range method.ParamTypes {
			texts = append(texts, param.Type)
		}
		for _, result := range method.Results {
			texts = append(texts, result.Type)
		}
		loose := shape.firstLooseText(append(texts, method.Returns))
		if loose == "" || !isOpenType(file, method.Owner) ||
			!isOpenMember(file.Language, method.Name) || isSerializer(method.Name) {
			continue
		}
		found = append(found, site{
			method.Line,
			"interface method " + method.QualifiedName() + " takes or returns " + clip(loose),
		})
	}
	return found
}

func isOpenType(file *syntax.File, name string) bool {
	return slices.ContainsFunc(file.Names, func(declared syntax.Name) bool {
		return declared.Kind == syntax.NameType && declared.Name == name &&
			declared.Exported && !declared.Local
	})
}

func clip(text string) string {
	const limit = 80
	letters := []rune(strings.Join(strings.Fields(text), " "))
	if len(letters) <= limit {
		return string(letters)
	}
	return string(letters[:limit]) + "..."
}
