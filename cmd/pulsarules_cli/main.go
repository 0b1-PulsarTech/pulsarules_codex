package main

import (
	"errors"
	"flag"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/version"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/memorybudget"
)

func runsAsParserChild() bool {
	return tssyntax.RunChild(os.Args, os.Exit) || treesyntax.RunChild(os.Args, os.Exit)
}

func main() {
	memorybudget.Apply()
	if runsAsParserChild() {
		return
	}
	call, err := cli.Parse(os.Args[1:], flags.ReadEnvironment(), os.Stdout)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		die(err)
	}

	if call.Name == "" || cli.IsHelp(call.Name) {
		if err = cli.Usage(os.Stdout); err != nil {
			die(err)
		}
		return
	}
	if version.IsVersion(call.Name) {
		version.PrintVersion()
		return
	}

	if call.RunFast(os.Stdin) {
		return
	}

	var svc bootstrap.Services
	if !call.IsStandalone() {
		if svc, err = bootstrap.New(call.BootstrapOptions()); err != nil {
			os.Exit(call.HandleBootstrapErr(err))
		}
	}

	if err = call.Run(svc); err != nil {
		die(err)
	}
}

func die(err error) {
	if !errors.Is(err, command.ErrFindings) {
		cli.ReportError(os.Stderr, err)
	}
	os.Exit(command.ExitCode(err))
}
