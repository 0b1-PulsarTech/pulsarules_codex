package list

import (
	"flag"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Command struct {
	sources Sources
}

func New(sources Sources) *Command { return &Command{sources: sources} }

func (*Command) Bind(*flag.FlagSet) {}

func (cmd *Command) Run(index *knowledge.Index, args []string) error {
	return writeList(os.Stdout, request{
		idx:      index,
		src:      cmd.sources,
		kind:     kindOf(args),
		operands: operandsOf(args),
	})
}

func kindOf(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "skills"
}

func operandsOf(args []string) []string {
	if len(args) > 1 {
		return args[1:]
	}
	return nil
}
