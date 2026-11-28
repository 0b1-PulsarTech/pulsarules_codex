package ide

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type ExecClaude struct{}

func (ExecClaude) Installed() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

func (ExecClaude) RemoveUser(name string) error {
	// Fixed binary and verb; the name comes from the user's own file.
	//nolint:gosec // see above.
	cmd := exec.CommandContext(
		context.Background(), "claude", "mcp", "remove", "--scope", "user", "--", name,
	)
	var stderr cappedBuffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("claude mcp remove: %w%s", err, stderr.firstLine())
	}
	return nil
}

const stderrLimit = 200

type cappedBuffer struct{ data []byte }

func (buf *cappedBuffer) Write(chunk []byte) (int, error) {
	if room := stderrLimit + stderrLimit - len(buf.data); room > 0 {
		buf.data = append(buf.data, chunk[:min(room, len(chunk))]...)
	}
	return len(chunk), nil
}

func (buf *cappedBuffer) firstLine() string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(buf.data)), "\n")
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}
	return ": stderr " + strconv.Quote(line[:min(len(line), stderrLimit)])
}
