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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/examplecompile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/skillcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/overlay"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Command struct {
	env      flags.Environment
	overlays []string
}

func New(env flags.Environment) *Command { return &Command{env: env} }

func (cmd *Command) Bind(fs *flag.FlagSet) {
	fs.Var(
		flags.NewRepeatable(&cmd.overlays),
		"overlay",
		"validate with a private knowledge overlay merged in (repeatable): `NAME|DIR`",
	)
}

func (cmd *Command) Run(
	idx *knowledge.Index, assets templates.Set, rnd *render.Renderer,
) error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("working directory: %w", err)
	}
	specs := overlay.Specs(cmd.overlays, cmd.env.Overlays)
	if _, err = overlay.Apply(idx, specs, cmd.env.UserConfigDir, root); err != nil {
		return fmt.Errorf("apply overlays: %w", err)
	}
	result := validate.Validate(
		idx,
		registry.RuleAnalyzersCheck,
		evals.ValidateCheck,
		agentcheck.RenderCheck(rnd),
		skillcheck.Generated(assets),
		examplecompile.Check(examplecompile.Options{NotRun: printNotRun}),
	)
	if !result.OK() {
		printProblems(os.Stderr, result.Errors)
		return errors.New("validation failed")
	}
	fmt.Println(summaryLine(idx))
	return nil
}

func summaryLine(idx *knowledge.Index) string {
	return fmt.Sprintf("ok: %d rules, %d patterns, %d workflows, %d skills, %d subagents",
		len(idx.Rules), len(idx.Patterns), len(idx.Workflows), len(idx.Skills), len(idx.Subagents))
}

func printNotRun(line string) {
	_, _ = fmt.Fprintln(os.Stderr, printable.Line(line))
}

func printProblems(out io.Writer, problems []string) {
	_, _ = fmt.Fprintln(out, "validation failed:")
	for _, problem := range problems {
		_, _ = fmt.Fprintf(out, "  - %s\n", printable.Line(problem))
	}
}
