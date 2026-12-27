package projectfile

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type validator struct {
	rules     Rules
	analyzers map[string]AnalyzerEntry
	delegated map[string]bool
	root      *strictyaml.Field
	problems  *strictyaml.Problems
}

func (file *File) Validate(rules Rules) error {
	problems := strictyaml.NewProblems(file.Path)
	file.check(rules, strictyaml.Root(), problems)
	return problems.Err()
}

func (file *File) check(rules Rules, root *strictyaml.Field, problems *strictyaml.Problems) {
	val := &validator{
		rules: rules, analyzers: file.Analyzers, delegated: delegatedIDs(file.Delegated),
		root: root, problems: problems,
	}
	val.checkHeader(file)
	val.checkLayoutPolicy(file)
	val.checkMCP(file.MCP)
	val.checkLanguages(file)
	file.Hooks.Check(val.root, val.problems)
	file.Subagents.Check(val.root, val.problems)
	file.Gate.Check(val.root, val.problems)
	file.Spend.Check(val.root, val.problems)
	for _, dir := range file.SkipDirs {
		if dir == "" || strings.ContainsAny(dir, `/\`) {
			val.fail(
				val.root.Key("skip_dirs"), "%q is not a directory basename",
				strictyaml.ClipValue(dir),
			)
		}
	}
	globs := val.checkGlobs(val.root.Key("tests"), file.Tests)
	for idx, entry := range file.Overrides {
		field := val.root.Key("overrides").Item(idx).Key("files")
		globs = append(globs, val.checkGlobs(field, entry.Files)...)
	}
	inBudget := val.checkGlobBudget(globs)
	for _, id := range slices.Sorted(maps.Keys(file.Analyzers)) {
		entry := file.Analyzers[id]
		field := val.root.Key("analyzers").Key(id)
		val.checkAnalyzer(field, id)
		val.checkSeverity(field.Key("severity"), entry.Severity)
		val.checkAnalyzerParams(field.Key("params"), id, entry.Params)
	}
	if inBudget {
		val.checkOverrides(file.Overrides)
	}
	val.checkDelegated(file.Delegated)
}

func (val *validator) fail(at *strictyaml.Field, format string, args ...any) {
	val.problems.Report(at, format, args...)
}

func (val *validator) checkHeader(file *File) {
	version := val.root.Key("version")
	switch {
	case file.Version == 0:
		val.fail(version, "required")
	case file.Version != SupportedVersion:
		val.fail(version, "unsupported %d (want %d)", file.Version, SupportedVersion)
	}
	if file.Preset != "" && !config.ValidPreset(file.Preset) {
		val.fail(val.root.Key("preset"), "%s",
			config.UnknownPreset("unknown preset", strictyaml.ClipValue(file.Preset)))
	}
}

func (val *validator) checkAnalyzer(field *strictyaml.Field, id string) {
	known := val.rules.AnyAnalyzer || slices.Contains(val.rules.AnalyzerIDs, id)
	if !known && !val.delegated[id] {
		val.fail(field, "unknown analyzer")
	}
}

func (val *validator) checkOverrideAnalyzer(field *strictyaml.Field, id string) {
	// A sub-ID such as golangci-lint/errcheck names one linter of a delegated analyzer.
	base, _, _ := strings.Cut(id, "/")
	val.checkAnalyzer(field, base)
}

func (val *validator) checkSeverity(field *strictyaml.Field, severity string) {
	if _, known := finding.ParseSeverity(severity); severity != "" && !known {
		val.fail(field, "invalid severity %q (want %s)",
			strictyaml.ClipValue(severity), strings.Join(finding.AssignableNames(), "|"))
	}
}

func (val *validator) checkDelegated(entries []DelegatedEntry) {
	seen := make(map[string]bool, len(entries))
	for idx, entry := range entries {
		field := val.root.Key("delegated").Item(idx)
		val.checkDelegatedID(field.Key("id"), entry.ID, seen)
		if len(entry.Run) == 0 {
			val.fail(field.Key("run"), "required")
		}
		if entry.Dir != "" && !filepath.IsLocal(entry.Dir) {
			val.fail(field.Key("dir"), "%q must be a relative path inside the project",
				strictyaml.ClipValue(entry.Dir))
		}
		val.checkDelegatedTuning(field, entry)
		if !slices.Contains(val.rules.DelegatedFormats, entry.Format) {
			val.fail(field.Key("format"), "unknown format %q (want %s)",
				strictyaml.ClipValue(entry.Format), strings.Join(val.rules.DelegatedFormats, "|"))
		}
	}
}

func (val *validator) checkDelegatedID(field *strictyaml.Field, id string, seen map[string]bool) {
	const maxDelegatedIDBytes = 64
	const idAlnum = "abcdefghijklmnopqrstuvwxyz0123456789"
	switch {
	case id == "":
		val.fail(field, "required")
	case slices.Contains(val.rules.ReservedIDs, id):
		val.fail(field, "%q is a built-in analyzer id", strictyaml.ClipValue(id))
	case len(id) > maxDelegatedIDBytes, strings.Trim(id, idAlnum+"_-") != "",
		!strings.Contains(idAlnum, id[:1]):
		val.fail(field, "%q is not a valid id (want [a-z0-9][a-z0-9_-]*, at most %d bytes)",
			strictyaml.ClipValue(id), maxDelegatedIDBytes)
	case seen[id]:
		val.fail(field, "duplicate id %q", strictyaml.ClipValue(id))
	}
	seen[id] = true
}

func delegatedIDs(entries []DelegatedEntry) map[string]bool {
	ids := make(map[string]bool, len(entries))
	for _, entry := range entries {
		ids[entry.ID] = entry.ID != ""
	}
	return ids
}

func (val *validator) checkDelegatedTuning(field *strictyaml.Field, entry DelegatedEntry) {
	const maxExitCode = 255

	for idx, code := range entry.Exits {
		if code < 1 || code > maxExitCode {
			val.fail(field.Key("exits").Item(idx), "%d must be an exit code from 1 to %d",
				code, maxExitCode)
		}
	}
	if entry.MinSeverity == "" {
		return
	}
	if err := finding.ValidateSeverityName(entry.MinSeverity); err != nil {
		val.fail(field.Key("min_severity"), "%v", err)
	}
}
