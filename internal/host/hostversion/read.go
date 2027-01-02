package hostversion

import (
	"context"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func Read(ctx context.Context, command string) string {
	const versionTimeout = 5 * time.Second
	result, err := process.Run(ctx, process.Command{
		Name: command, Args: []string{"--version"}, Timeout: versionTimeout,
	})
	if err != nil {
		return ""
	}
	return result.Stdout
}
