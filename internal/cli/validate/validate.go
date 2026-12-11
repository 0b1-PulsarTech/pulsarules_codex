package validate

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/evals"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/agentcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/budgetcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/examplecompile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/guardcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/plaincheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/skillcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/overlay"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Command struct {
	env      flags.Environment
	overlays []string
	update   bool
	stdout   io.Writer
	stderr   io.Writer
}

func New(env flags.Environment) *Command { return &Command{env: env} }

func (cmd *Command) Bind(fs *flag.FlagSet) {
	fs.Var(
		flags.NewRepeatable(&cmd.overlays),
		"overlay",
		"validate with a private knowledge overlay merged in (repeatable): `NAME|DIR`",
	)
	fs.BoolVar(&cmd.update, guardcheck.UpdateFlag, false,
		"rewrite the example and Checked-by manifest from the rendered skills")
}

func (cmd *Command) Run(
	idx *knowledge.Index, assets templates.Set, rnd *render.Renderer, knowledgeRoot string,
) error {
	if cmd.update && knowledgeRoot == "" {
		return guardcheck.ErrEmbeddedManifest
	}
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("working directory: %w", err)
	}
	plain := plaincheck.Plain(idx)
	specs := overlay.Specs(cmd.overlays, cmd.env.Overlays)
	if _, err = overlay.Apply(idx, specs, cmd.env.UserConfigDir, root); err != nil {
		return fmt.Errorf("apply overlays: %w", err)
	}
	result := validate.Validate(idx, cmd.checks(knowledgeRoot, assets, rnd)...)
	result.Errors = append(plain, result.Errors...)
	result.Warn(idx, budgetcheck.Skills(rnd))
	printWarnings(cmd.errOut(), result.Warnings)
	if !result.OK() {
		printProblems(cmd.errOut(), result.Errors)
		return errors.New("validation failed")
	}
	if cmd.update && len(cmd.overlays) > 0 {
		return errors.New("--update-manifest records the public skills only: drop --overlay")
	}
	if cmd.update {
		if err = guardcheck.Update(knowledgeRoot, idx, rnd); err != nil {
			return fmt.Errorf("update manifest: %w", err)
		}
	}
	_, _ = fmt.Fprintln(cmd.out(), summaryLine(idx))
	return nil
}

func (cmd *Command) checks(
	knowledgeRoot string, assets templates.Set, rnd *render.Renderer,
) []validate.Check {
	guard := guardcheck.Check(knowledgeRoot, rnd)
	if cmd.update {
		guard = func(*knowledge.Index) []string { return nil }
	}
	return []validate.Check{
		registry.RuleAnalyzersCheck,
		evals.ValidateCheck,
		agentcheck.RenderCheck(rnd),
		skillcheck.Generated(assets),
		examplecompile.Check(examplecompile.Options{NotRun: printNotRun}),
		guard,
	}
}

func (cmd *Command) out() io.Writer {
	if cmd.stdout == nil {
		return os.Stdout
	}
	return cmd.stdout
}

func (cmd *Command) errOut() io.Writer {
	if cmd.stderr == nil {
		return os.Stderr
	}
	return cmd.stderr
}

func summaryLine(idx *knowledge.Index) string {
	return fmt.Sprintf("ok: %d rules, %d patterns, %d workflows, %d skills, %d subagents",
		len(idx.Rules), len(idx.Patterns), len(idx.Workflows), len(idx.Skills), len(idx.Subagents))
}

func printNotRun(line string) {
	_, _ = fmt.Fprintln(os.Stderr, printable.Line(line))
}

func printWarnings(out io.Writer, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	_, _ = fmt.Fprintln(out, "warnings:")
	for _, warning := range warnings {
		_, _ = fmt.Fprintf(out, "  - %s\n", printable.Line(warning))
	}
}

func printProblems(out io.Writer, problems []string) {
	_, _ = fmt.Fprintln(out, "validation failed:")
	for _, problem := range problems {
		_, _ = fmt.Fprintf(out, "  - %s\n", printable.Line(problem))
	}
}
