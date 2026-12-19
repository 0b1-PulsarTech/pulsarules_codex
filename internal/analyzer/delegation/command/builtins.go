package command

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type builtinScope string

const (
	scopeRoot     builtinScope = "root"
	scopeDir      builtinScope = "dir"
	scopeFiles    builtinScope = "files"
	scopePresence builtinScope = "presence"
)

type builtin struct {
	id         string
	lang       language.ID
	format     string
	run        []string
	scope      builtinScope
	marker     string
	extensions []string
	skipSvelte bool
	outermost  bool
}

const sarifFormat = "sarif-2.1.0"

func builtins() []builtin {
	return []builtin{
		{
			id: "ruff", lang: language.Python, format: "ruff-check-json",
			run:   []string{"ruff", "check", "--output-format=json", "."},
			scope: scopeRoot,
		},
		{
			id: "tsgo", lang: language.TypeScript, format: "tsc-text",
			run:   []string{"tsgo", "--noEmit", "--pretty", "false"},
			scope: scopeDir, marker: "tsconfig.json", skipSvelte: true,
		},
		{
			id: "biome-lint", lang: language.TypeScript, format: "biome-json",
			run: []string{
				"biome", "lint", "--reporter=json", "--skip=correctness/noUnusedVariables",
				"--skip=correctness/noUnusedImports", ".",
			},
			scope: scopeDir, marker: "biome.json", outermost: true,
		},
		{
			id: "sqruff", lang: language.SQL, format: "sqruff-json",
			run:   []string{"sqruff", "lint", "--format=json", "."},
			scope: scopeDir, marker: ".sqruff",
		},
		{
			id: "shellcheck", lang: language.Shell, format: "shellcheck-json1",
			run:   []string{"shellcheck", "--format=json1"},
			scope: scopeFiles, extensions: []string{".sh", ".bash"},
		},
		{
			id: "actionlint", lang: language.YAML, format: "actionlint-json",
			run:   []string{"actionlint", "-format", "{{json .}}"},
			scope: scopePresence, marker: ".github/workflows/",
		},
		{
			id: "hadolint", lang: language.Dockerfile, format: sarifFormat,
			run:   []string{"hadolint", "-f", "sarif"},
			scope: scopeFiles, extensions: []string{".dockerfile"},
		},
		{
			id: "tflint", lang: language.Terraform, format: sarifFormat,
			run:   []string{"tflint", "--format", "sarif", "--force", "--recursive"},
			scope: scopePresence, marker: ".tflint.hcl", extensions: []string{".tf"},
		},
		{
			id: "zizmor", lang: language.YAML, format: sarifFormat,
			run:   []string{"zizmor", "--format", "sarif", "--no-exit-codes", "--offline", "."},
			scope: scopePresence, marker: ".github/workflows/",
		},
	}
}

func (row builtin) fileEntries(cfg *pass.AnalysisConfig, listed listing) []pass.DelegatedCommand {
	if hasConfigured(cfg, row, func(string) bool { return true }) {
		return nil
	}
	var files []string
	for file := range listed {
		if slices.Contains(row.extensions, language.Extension(file)) {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return nil
	}
	slices.Sort(files)
	entry := row.command("")
	entry.Run = append(entry.Run, "--")
	entry.Run = append(entry.Run, files...)
	return []pass.DelegatedCommand{entry}
}

func (row builtin) presenceEntries(
	cfg *pass.AnalysisConfig, listed listing,
) []pass.DelegatedCommand {
	if hasConfigured(cfg, row, func(string) bool { return true }) {
		return nil
	}
	for file := range listed {
		if strings.HasPrefix(file, row.marker) ||
			slices.Contains(row.extensions, language.Extension(file)) {
			return []pass.DelegatedCommand{row.command("")}
		}
	}
	return nil
}
