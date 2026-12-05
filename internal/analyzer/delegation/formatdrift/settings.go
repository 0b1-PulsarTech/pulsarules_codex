package formatdrift

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

const (
	ID = "formatter-drift"

	ParamFormatters  = "formatters"
	ParamMaxLen      = "max_line_length"
	ParamConcurrency = "concurrency"
	ParamTimeout     = "timeout_seconds"
)

type settings struct {
	commands       [][]string
	concurrency    int
	timeout        time.Duration
	problems       []string
	formatters     []string
	isListed       bool
	maxLen         int
	timeoutSeconds int
}

func schema() pass.Schema[settings] {
	const (
		defaultWorkers    = 4
		defaultTimeoutSec = 30
	)
	return pass.NewSchema(
		pass.Opaque(
			ParamFormatters, "formatters to run; unset detects them, an empty list is off",
			"detected", decodeFormatters,
			func(cfg *settings, value []string) { cfg.formatters, cfg.isListed = value, true },
		),
		pass.Int(
			ParamMaxLen, "golines line length; 0 reads the golangci config, then 100", 0,
			func(cfg *settings, value int) { cfg.maxLen = value },
		),
		pass.Int(
			ParamConcurrency, "formatter processes that run at once", defaultWorkers,
			func(cfg *settings, value int) { cfg.concurrency = value },
		),
		pass.Int(
			ParamTimeout, "seconds one formatter run may take", defaultTimeoutSec,
			func(cfg *settings, value int) { cfg.timeoutSeconds = value },
		).LoosensWhenRaised(),
	)
}

func decodeFormatters(raw any) ([]string, string) {
	return pass.ParamSet{ParamFormatters: raw}.Strings(ParamFormatters, nil), ""
}

func readSettings(params pass.ParamSet, files source.Provider) settings {
	const defaultMaxLen = 100
	cfg, problems := schema().Decode(params)
	cfg.problems = problems
	cfg.timeout = time.Duration(cfg.timeoutSeconds) * time.Second
	if cfg.maxLen <= 0 {
		cfg.maxLen = golangciMaxLen(files)
	}
	cfg.maxLen = cmp.Or(cfg.maxLen, defaultMaxLen)
	if _, isSet := params["commands"]; isSet {
		cfg.problems = append(cfg.problems, "commands: removed, name the formatters instead")
	}
	for _, name := range cfg.formatters {
		argv, ok := formatterArgv(name, cfg.maxLen)
		if !ok {
			cfg.problems = append(cfg.problems, fmt.Sprintf(
				"%s: %q is not one of %s",
				ParamFormatters,
				name,
				strings.Join(formatterNames(), ", "),
			))
			continue
		}
		cfg.commands = append(cfg.commands, argv)
	}
	if !cfg.isListed {
		cfg.commands = append(cfg.commands, autoCommands()...)
	}
	return cfg
}

func formatterArgv(name string, maxLen int) ([]string, bool) {
	// Every argv is built from constants and maxLen; no config string reaches it.
	switch name {
	case "gofumpt":
		return []string{"gofumpt", "-l"}, true
	case "gofmt":
		return []string{"gofmt", "-l"}, true
	case "goimports":
		return []string{"goimports", "-l"}, true
	case "golines":
		return []string{"golines", "--dry-run", "-m", strconv.Itoa(maxLen)}, true
	case "dart":
		return []string{"dart", "format", "--output=none", "--show=changed", "--summary=none"}, true
	case "ruff":
		return []string{"ruff", "format", "--quiet"}, true
	case "biome":
		return []string{"biome", "format", "--write"}, true
	}
	return nil, false
}

func formatterNames() []string {
	return []string{"gofumpt", "gofmt", "goimports", "golines", "dart", "ruff", "biome"}
}

func formats(command []string, file string) bool {
	switch filepath.Base(command[0]) {
	case "dart":
		return filepath.Ext(file) == ".dart"
	case "ruff":
		return filepath.Ext(file) == ".py"
	case "biome":
		return isBiomeFile(filepath.Ext(file))
	}
	return filepath.Ext(file) == ".go"
}
