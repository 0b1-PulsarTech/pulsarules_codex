package loosedict

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/typeescape"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	shapeField  = "field"
	shapeType   = "type"
	shapeMethod = "method"
	shapeKey    = "key"
)

type settings struct {
	testSupport pass.Globs
	boundary    pass.Globs
	shapes      []string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
		pass.GlobList(
			"boundary_paths", "globs of transport and adapter code that reads the raw shape",
			append(typeescape.BoundaryPaths(), "**/routes/**"),
			func(cfg *settings, value pass.Globs) { cfg.boundary = value },
		),
		pass.Strings(
			"shapes", "places judged besides signatures: field, type, method, key, or none",
			allShapes(), func(cfg *settings, value []string) { cfg.shapes = value },
		),
	).Across(shapesProblem)
}

func allShapes() []string {
	return []string{shapeField, shapeType, shapeMethod, shapeKey}
}

func shapesProblem(cfg settings) string {
	// An empty list keeps the default, so a project that wants no shape says it.
	const shapeNone = "none"
	if slices.Contains(cfg.shapes, shapeNone) {
		if len(cfg.shapes) > 1 {
			return "shapes: none stands alone"
		}
		return ""
	}
	for _, name := range cfg.shapes {
		if !slices.Contains(allShapes(), name) {
			return fmt.Sprintf(
				"shapes: %q is not one of %s, none", name, strings.Join(allShapes(), ", "),
			)
		}
	}
	return ""
}

func (cfg settings) judges(shape string) bool { return slices.Contains(cfg.shapes, shape) }
