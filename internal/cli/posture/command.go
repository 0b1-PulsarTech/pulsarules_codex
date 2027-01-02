package posture

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/posture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
)

type Command struct {
	command.Apply
	target    string
	isRemoval bool
}

type Collaborators struct {
	Scope         flags.Scope
	XDGConfigHome string
	Templates     fs.FS
}

func (cmd *Command) Bind(set *flag.FlagSet) {
	set.StringVar(&cmd.target, "target", "",
		"agents `NAMES`, comma separated: claude, opencode, codex, antigravity "+
			"(default: the agents that have a global folder)")
	set.BoolVar(&cmd.isRemoval, "remove", false, "take the posture out instead")
	cmd.BindApply(set)
}

func (cmd *Command) Run(out io.Writer, deps Collaborators) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	var homes posture.Homes
	if homes, err = cmd.homes(deps); err != nil {
		return err
	}
	var text string
	if text, err = contract.Posture(deps.Templates); err != nil {
		return fmt.Errorf("load posture: %w", err)
	}
	intent := posture.IntentWrite
	if cmd.isRemoval {
		intent = posture.IntentRemove
	}
	steps := posture.Plan(homes, text, intent)
	var (
		applied int
		ledger  ownedfile.Ledger
	)
	if isApply {
		applied, ledger, err = posture.Apply(steps, text)
	}
	if writeErr := command.Write(out, describe(steps, applied, ledger)); writeErr != nil {
		return errors.Join(err, writeErr)
	}
	if err != nil {
		return fmt.Errorf("apply posture: %w", err)
	}
	isStopped := slices.ContainsFunc(steps, func(step posture.Step) bool {
		return step.Action == posture.ActionBlocked
	})
	if isApply && isStopped {
		return command.ErrFindings
	}
	return nil
}

func (cmd *Command) homes(deps Collaborators) (homes posture.Homes, err error) {
	if deps.Scope.Home == "" {
		return homes, errors.New("resolve home: home directory is unknown")
	}
	var all posture.Homes
	if all, err = HomesFor(deps.Scope, deps.XDGConfigHome); err != nil {
		return homes, err
	}
	homes.User = all.User
	fields := map[string]struct{ from, to *string }{
		posture.HostClaude:      {&all.Claude, &homes.Claude},
		posture.HostOpencode:    {&all.Opencode, &homes.Opencode},
		posture.HostCodex:       {&all.Codex, &homes.Codex},
		posture.HostAntigravity: {&all.Gemini, &homes.Gemini},
	}
	if cmd.target == "" {
		for _, field := range fields {
			if found, statErr := os.Stat(*field.from); statErr == nil && found.IsDir() {
				*field.to = *field.from
			}
		}
		return homes, nil
	}
	for name := range strings.SplitSeq(cmd.target, ",") {
		field, isKnown := fields[strings.TrimSpace(name)]
		if !isKnown {
			return homes, fmt.Errorf("%w: unknown --target %q", command.ErrUsage, name)
		}
		*field.to = *field.from
	}
	return homes, nil
}

func HomesFor(scope flags.Scope, xdgConfigHome string) (homes posture.Homes, err error) {
	homes.User = scope.Home
	if homes.Claude, err = flags.UserClaudeDir(scope); err != nil {
		return homes, fmt.Errorf("locate claude: %w", err)
	}
	if homes.Codex, err = flags.UserCodexDir(scope); err != nil {
		return homes, fmt.Errorf("locate codex: %w", err)
	}
	// The XDG rule is that a relative directory counts as unset.
	if !filepath.IsAbs(xdgConfigHome) {
		xdgConfigHome = ""
	}
	base := cmp.Or(xdgConfigHome, filepath.Join(scope.Home, ".config"))
	homes.Opencode = filepath.Join(base, "opencode")
	homes.Gemini = filepath.Join(scope.Home, ".gemini")
	return homes, nil
}

func describe(steps []posture.Step, applied int, ledger ownedfile.Ledger) string {
	candidates := 0
	var lines strings.Builder
	for _, step := range steps {
		if step.Action == posture.ActionWrite || step.Action == posture.ActionRemove {
			candidates++
		}
		fmt.Fprintf(&lines, "host=%s action=%s path=%q", step.Host, step.Action, step.Path)
		if step.Detail != "" {
			fmt.Fprintf(&lines, " detail=%q", step.Detail)
		}
		lines.WriteByte('\n')
	}
	for _, note := range slices.Concat(ledger.BackedUp, ledger.Restored) {
		lines.WriteString(note + "\n")
	}
	return fmt.Sprintf("candidates=%d applied=%d\n", candidates, applied) + lines.String()
}
