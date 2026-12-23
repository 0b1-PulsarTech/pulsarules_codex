package run

import (
	"context"
	"slices"
	"strings"
	"time"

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
	added := strings.Fields(strings.TrimPrefix(pairs[last], goFlagsPrefix))
	kept := slices.DeleteFunc(
		strings.Fields(runner.ambientGoFlags(ctx, dir)),
		func(flag string) bool {
			return slices.ContainsFunc(added, func(other string) bool {
				return goFlagName(other) == goFlagName(flag)
			})
		},
	)
	pairs[last] = goFlagsPrefix + strings.Join(append(kept, added...), " ")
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

func goFlagName(flag string) string {
	name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
	return name
}
