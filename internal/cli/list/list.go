package list

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Command struct {
	sources Sources
	format  string
}

func New(sources Sources) *Command { return &Command{sources: sources} }

func (cmd *Command) Bind(flags *flag.FlagSet) {
	flags.StringVar(
		&cmd.format, "format", formatText, "output format `text|json` (json: analyzers)",
	)
}

func (cmd *Command) Run(index *knowledge.Index, args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	format := flags.String("format", cmd.format, "")
	if len(args) > 1 {
		if err := flags.Parse(args[1:]); err != nil {
			return fmt.Errorf("list flags: %w", err)
		}
	}
	return writeList(os.Stdout, request{
		idx:      index,
		src:      cmd.sources,
		kind:     kindOf(args),
		operands: flags.Args(),
		format:   cmp.Or(*format, formatText),
	})
}

func kindOf(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "skills"
}
