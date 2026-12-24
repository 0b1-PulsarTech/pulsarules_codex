package run

import (
	"context"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

const goFlagsPrefix = "GOFLAGS="

func (runner *Runner) withAmbientGoFlags(ctx context.Context, dir string, pairs []string) []string {
	// A step's GOFLAGS would replace the machine's, dropping flags such as -trimpath.
	isGoFlags := func(pair string) bool { return strings.HasPrefix(pair, goFlagsPrefix) }
	last := -1
	for idx, pair := range pairs {
		if isGoFlags(pair) {
			last = idx
		}
	}
	if last < 0 {
		return pairs
	}
	added := strings.TrimPrefix(pairs[last], goFlagsPrefix)
	pairs[last] = goFlagsPrefix + gate.JoinGoFlags(runner.ambientGoFlags(ctx, dir), added)
	return pairs
}

func (runner *Runner) ambientGoFlags(ctx context.Context, dir string) string {
	if value := runner.opts.Getenv("GOFLAGS"); value != "" {
		return value
	}
	const lookupTimeout = time.Minute
	res, err := runner.opts.Exec(ctx, process.Command{
		Name: "go", Args: []string{"env", "GOFLAGS"}, Dir: dir, Timeout: lookupTimeout,
	})
	// Without a go to ask there is nothing to keep, and the step itself reports the tool.
	if err != nil {
		return ""
	}
	return strings.TrimSpace(res.Stdout)
}
