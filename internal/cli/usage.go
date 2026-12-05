package cli

import (
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/version"
)

//go:embed usage.txt
var usageProse string

func Usage(out io.Writer) error {
	synopsis, err := synopsisLines()
	if err != nil {
		return err
	}
	var text strings.Builder
	text.WriteString("pulsarules_cli - render and manage engineering-standards skills\n\nUsage:\n")
	for _, line := range synopsis {
		text.WriteString("  pulsarules_cli " + line + "\n")
	}
	text.WriteString("\n" + usageProse)
	if _, err = io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write usage: %w", err)
	}
	return nil
}

func synopsisLines() ([]string, error) {
	lines := make([]string, 0, len(table())+1)
	for _, candidate := range table() {
		var root, logLevel string
		env := flags.Environment{}
		flagSet := newFlagSet(candidate.name, candidate.build(env), env, &root, &logLevel)
		terms, err := command.Synopsis(flagSet, candidate.terms)
		if err != nil {
			return nil, fmt.Errorf("synopsis of %s: %w", candidate.name, err)
		}
		lines = append(lines, strings.TrimSpace(candidate.name+" "+terms))
	}
	return append(lines, version.Names()[0]), nil
}

func HelpNames() []string {
	return []string{"help", "-h", "--help"}
}

func IsHelp(arg string) bool {
	return slices.Contains(HelpNames(), arg)
}
