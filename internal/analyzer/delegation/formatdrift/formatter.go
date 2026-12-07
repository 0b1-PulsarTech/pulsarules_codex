package formatdrift

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/tools"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type formatter struct {
	name       string
	argv       func(maxLen int) []string
	extensions []string
	languages  []language.ID
	findConfig func(files source.Provider, file string) (rel, conf string, content []byte)
	// needsConfig skips a file no config file styles; the tool has no canonical default.
	needsConfig bool
	// isAuto runs the formatter when the formatters param is unset and the tool is on PATH.
	isAuto bool
}

func fixed(args ...string) func(int) []string {
	return func(int) []string { return slices.Clone(args) }
}

func goConfig(files source.Provider, file string) (rel, conf string, content []byte) {
	rel, content = findModule(files, file)
	return rel, "go.mod", content
}

func formatters() []formatter {
	goFiles := language.Extensions(language.Go)
	goOnly := []language.ID{language.Go}
	// Every argv is built from constants and maxLen; no config string reaches it.
	return []formatter{
		{
			name: "gofumpt", argv: fixed("gofumpt", "-l"),
			extensions: goFiles, languages: goOnly, findConfig: goConfig,
		},
		{
			name: "gofmt", argv: fixed("gofmt", "-l"),
			extensions: goFiles, languages: goOnly, findConfig: goConfig,
		},
		{
			name: "goimports", argv: fixed("goimports", "-l"),
			extensions: goFiles, languages: goOnly, findConfig: goConfig,
		},
		{
			name: "golines",
			argv: func(maxLen int) []string {
				return []string{"golines", "--dry-run", "-m", strconv.Itoa(maxLen)}
			},
			extensions: goFiles, languages: goOnly, findConfig: goConfig,
		},
		{
			name: "dart",
			argv: fixed(
				"dart",
				"format",
				"--output=none",
				"--show=changed",
				"--summary=none",
			),
			extensions: language.Extensions(language.Dart),
			languages:  []language.ID{language.Dart},
		},
		{
			name: "ruff", argv: fixed("ruff", "format", "--quiet"),
			extensions: language.Extensions(language.Python),
			languages:  []language.ID{language.Python}, findConfig: findRuffConfig,
		},
		{
			name: "biome", argv: fixed("biome", "format", "--write"),
			extensions: biomeExtensions(), languages: biomeLanguages(), findConfig: findBiomeConfig,
			needsConfig: true, isAuto: true,
		},
	}
}

func Tools() []tools.Tool {
	rows := formatters()
	known := make([]tools.Tool, 0, len(rows))
	for _, row := range rows {
		known = append(known, tools.Tool{Name: row.name, Analyzer: ID, Languages: row.languages})
	}
	return known
}

func formatterNames() []string {
	rows := formatters()
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.name)
	}
	return names
}

func formatterArgv(name string, maxLen int) ([]string, bool) {
	for _, row := range formatters() {
		if row.name == name {
			return row.argv(maxLen), true
		}
	}
	return nil, false
}

func forExtension(extension string) (formatter, bool) {
	for _, row := range formatters() {
		if slices.Contains(row.extensions, extension) {
			return row, true
		}
	}
	return formatter{}, false
}

func formattedExtensions() []string {
	var all []string
	for _, row := range formatters() {
		all = append(all, row.extensions...)
	}
	return all
}

func formats(command []string, file string) bool {
	name := filepath.Base(command[0])
	for _, row := range formatters() {
		if row.name == name {
			return slices.Contains(row.extensions, filepath.Ext(file))
		}
	}
	return false
}

func reportMissingAuto(ctx *pass.Context, jobs []job) {
	for _, row := range formatters() {
		if !row.isAuto || !ctx.Applies(row.languages...) {
			continue
		}
		if _, err := exec.LookPath(row.name); err == nil {
			continue
		}
		if slices.ContainsFunc(
			jobs,
			func(work job) bool { return formats([]string{row.name}, work.path) },
		) {
			ctx.NotRun.Report(ID, "binary not found: "+row.name)
		}
	}
}

func autoCommands() [][]string {
	var commands [][]string
	for _, row := range formatters() {
		if _, err := exec.LookPath(row.name); row.isAuto && err == nil {
			commands = append(commands, row.argv(0))
		}
	}
	return commands
}

func isUnstyled(work job, extension string) bool {
	row, isFound := forExtension(extension)
	return isFound && row.needsConfig && work.mod == nil
}

func newJob(files source.Provider, file, extension string, content []byte) job {
	work := job{path: file, rel: file, content: content}
	row, isFound := forExtension(extension)
	if isFound && row.findConfig != nil {
		work.rel, work.confName, work.mod = row.findConfig(files, file)
	}
	return work
}
