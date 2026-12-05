package projectfile

import (
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func (val *validator) checkAnalyzerParams(
	field *strictyaml.Field, id string, params map[string]any,
) {
	schema := val.rules.Params[id]
	val.checkParamNames(field, schema, params, func(pass.ParamSpec) bool { return true })
	if schema == nil {
		return
	}
	val.reportProblems(field, schema, schema.Check(params), nil)
}

func (val *validator) checkOverrideParams(
	field *strictyaml.Field, id string, params map[string]any,
) {
	if params == nil {
		return
	}
	schema := val.rules.Params[id]
	if !hasPerPath(schema) {
		val.fail(field, "per-path params are not supported for %s", strictyaml.ClipValue(id))
		return
	}
	val.checkParamNames(
		field,
		schema,
		params,
		func(spec pass.ParamSpec) bool { return spec.PerPath },
	)
	project := val.analyzers[id].Params
	// A cross-field rule sees the project value of the key the override leaves alone.
	merged := maps.Clone(project)
	if merged == nil {
		merged = map[string]any{}
	}
	maps.Copy(merged, params)
	val.reportProblems(field, schema, schema.Check(merged), schema.Check(project))
}

func (val *validator) checkParamNames(
	field *strictyaml.Field, schema pass.ParamSchema, params map[string]any,
	isAllowed func(pass.ParamSpec) bool,
) {
	var specs []pass.ParamSpec
	if schema != nil {
		specs = schema.Specs()
	}
	for _, key := range slices.Sorted(maps.Keys(params)) {
		idx := slices.IndexFunc(specs, func(spec pass.ParamSpec) bool { return spec.Name == key })
		switch {
		case idx < 0:
			val.fail(field.Key(key), "unknown param")
		case !isAllowed(specs[idx]):
			val.fail(field.Key(key), "%s is not supported per path", key)
		}
	}
}

func (val *validator) reportProblems(
	field *strictyaml.Field, schema pass.ParamSchema, problems, already []string,
) {
	specs := schema.Specs()
	for _, problem := range problems {
		if slices.Contains(already, problem) {
			continue
		}
		key, reason, isKeyed := strings.Cut(problem, ": ")
		isParam := slices.ContainsFunc(specs, func(spec pass.ParamSpec) bool {
			return spec.Name == key
		})
		if !isKeyed || !isParam {
			val.fail(field, "%s", problem)
			continue
		}
		val.fail(field.Key(key), "%s", reason)
	}
}

func hasPerPath(schema pass.ParamSchema) bool {
	if schema == nil {
		return false
	}
	return slices.ContainsFunc(schema.Specs(), func(spec pass.ParamSpec) bool {
		return spec.PerPath
	})
}
