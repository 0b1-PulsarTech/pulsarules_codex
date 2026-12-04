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
	commands    [][]string
	concurrency int
	timeout     time.Duration
	problems    []string
}

func readSettings(params pass.ParamSet, files source.Provider) settings {
	const (
		defaultMaxLen     = 100
		defaultWorkers    = 4
		defaultTimeoutSec = 30
	)
	maxLen := params.Int(ParamMaxLen, 0)
	if maxLen <= 0 {
		maxLen = golangciMaxLen(files)
	}
	if maxLen <= 0 {
		maxLen = defaultMaxLen
	}
	cfg := settings{
		concurrency: params.Int(ParamConcurrency, defaultWorkers),
		timeout:     defaultTimeoutSec * time.Second,
	}
	if _, isSet := params[ParamTimeout]; isSet {
		seconds := params.Int(ParamTimeout, 0)
		if seconds <= 0 {
			cfg.problems = append(cfg.problems, ParamTimeout+": must be greater than 0")
		}
		cfg.timeout = cmp.Or(time.Duration(seconds)*time.Second, cfg.timeout)
	}
	if _, isSet := params["commands"]; isSet {
		cfg.problems = append(cfg.problems, "commands: removed, name the formatters instead")
	}
	for _, name := range params.Strings(ParamFormatters, nil) {
		argv, ok := formatterArgv(name, maxLen)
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
	if _, isSet := params[ParamFormatters]; !isSet {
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
