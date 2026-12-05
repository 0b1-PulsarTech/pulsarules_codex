package list

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
)

func paramKindNames() map[pass.ParamKind]string {
	return map[pass.ParamKind]string{
		pass.KindInt:     "int",
		pass.KindCount:   "count",
		pass.KindBool:    "bool",
		pass.KindString:  "string",
		pass.KindStrings: "strings",
		pass.KindGlobs:   "globs",
		pass.KindOpaque:  "opaque",
	}
}

func writeAnalyzers(writer io.Writer, req request) error {
	views := analyzerViews(req.src)
	if len(req.operands) > 1 {
		return fmt.Errorf("list analyzers takes at most one id, got %d", len(req.operands))
	}
	if len(req.operands) == 1 {
		idx := slices.IndexFunc(views, func(view analyzerJSON) bool {
			return view.ID == req.operands[0]
		})
		if idx < 0 {
			return fmt.Errorf("unknown analyzer %q (see: list analyzers)", req.operands[0])
		}
		views = views[idx : idx+1]
	}
	isOne := len(req.operands) == 1
	switch {
	case req.format == formatJSON && isOne:
		return renderJSON(writer, views[0])
	case req.format == formatJSON:
		return renderJSON(writer, views)
	case isOne:
		writeDescribe(writer, views[0])
	default:
		writeTable(writer, views)
	}
	return nil
}

func analyzerViews(src Sources) []analyzerJSON {
	listings := src.Catalog()
	views := make([]analyzerJSON, len(listings))
	for idx, listing := range listings {
		views[idx] = viewOf(src, listing)
	}
	return views
}

func viewOf(src Sources, listing registry.Listing) analyzerJSON {
	view := analyzerJSON{
		ID: listing.ID, Group: listing.Group, Scope: listing.Scope, Rule: listing.Rule,
		Severity: listing.Severity, Summary: listing.Summary, Internal: listing.Internal,
		Languages: []string{}, Params: []paramJSON{},
	}
	for _, id := range listing.Languages {
		view.Languages = append(view.Languages, string(id))
	}
	for _, spec := range listing.Params {
		view.Params = append(view.Params, paramOf(src, listing.ID, spec))
	}
	return view
}

func paramOf(src Sources, analyzerID string, spec pass.ParamSpec) paramJSON {
	param := paramJSON{
		Name: spec.Name, Kind: paramKindNames()[spec.Kind], Default: spec.Default,
		Doc: spec.Doc, PerPath: spec.PerPath, Presets: map[string]string{},
	}
	for _, preset := range src.Presets() {
		if value, found := src.PresetParam(preset, analyzerID, spec.Name); found {
			param.Presets[preset] = fmt.Sprint(value)
		}
	}
	return param
}

func writeTable(writer io.Writer, views []analyzerJSON) {
	_, _ = fmt.Fprintln(writer, "ID\tGROUP\tSCOPE\tSEVERITY\tSUMMARY")
	for _, view := range views {
		writeRow(writer, view.ID, view.Group, view.Scope, view.Severity, view.Summary)
	}
}

func writeDescribe(writer io.Writer, view analyzerJSON) {
	writeRow(writer, "id", view.ID)
	writeRow(writer, "group", view.Group)
	writeRow(writer, "scope", view.Scope)
	writeRow(writer, "rule", view.Rule)
	writeRow(writer, "severity", view.Severity)
	writeRow(writer, "summary", view.Summary)
	languages := "all"
	if len(view.Languages) > 0 {
		languages = strings.Join(view.Languages, ", ")
	}
	writeRow(writer, "languages", languages)
	if view.Internal {
		writeRow(writer, "internal", "yes")
	}
	_, _ = fmt.Fprintln(writer)
	if len(view.Params) == 0 {
		writeRow(writer, "params", "none")
		return
	}
	_, _ = fmt.Fprintln(writer, "PARAM\tKIND\tDEFAULT\tPER-PATH\tPRESETS\tDOC")
	for _, param := range view.Params {
		perPath := "no"
		if param.PerPath {
			perPath = "yes"
		}
		writeRow(
			writer, param.Name, param.Kind, dashIfEmpty(param.Default),
			perPath, presetCell(param.Presets), dashIfEmpty(param.Doc),
		)
	}
}

func presetCell(values map[string]string) string {
	cells := make([]string, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		cells = append(cells, name+"="+values[name])
	}
	return joinOrDash(cells)
}
