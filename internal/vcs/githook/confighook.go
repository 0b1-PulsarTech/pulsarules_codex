package githook

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const (
	configHook = "pulsarules-agents-file"
	// A config write that hangs must not hold install for ever.
	configTimeout = 30 * time.Second
)

const DisableConfigHook = "hook." + configHook + ".enabled=false"

func InstallConfigHook(dir string) (isActive bool, err error) {
	if _, err = vcs.CommonDir(dir); err != nil {
		return false, fmt.Errorf("find the repository: %w", err)
	}
	// Only a worktree missing the file starts the binary, and no outcome fails or prints.
	const command = `[ ! -d .git ] || exit 0; ` +
		`[ "$3" = 1 ] && [ ! -e AGENTS.md ] && [ ! -L AGENTS.md ] || exit 0; ` +
		`BIN="$(git rev-parse --path-format=absolute --git-common-dir)/hooks/` + selfbin.Name +
		`"; [ ! -x "$BIN" ] || "$BIN" link-agents --project . --here --apply >/dev/null 2>&1 || :; exit 0;`
	for _, entry := range []struct{ key, value string }{
		{"event", "post-checkout"}, {"command", command},
	} {
		if _, err = configure(dir, "--replace-all", "hook."+configHook+"."+entry.key,
			entry.value); err != nil {
			return false, fmt.Errorf("write the %s hook: %w", configHook, err)
		}
	}
	listed, listErr := vcs.RunGit(context.Background(), configTimeout, dir,
		"hook", "list", "post-checkout")
	// A git without hooks from config fails here or leaves the name out.
	return listErr == nil && slices.ContainsFunc(strings.Split(listed, "\n"), isConfigHook), nil
}

func isConfigHook(line string) bool {
	// A hook the owner disabled is listed after its state, and that git still knows it.
	return line == configHook || strings.HasSuffix(line, "\t"+configHook)
}

func RemoveConfigHook(dir string) error {
	if _, err := vcs.CommonDir(dir); err != nil {
		return fmt.Errorf("find the repository: %w", err)
	}
	names, err := configure(dir, "--name-only", "--list")
	if err != nil {
		return fmt.Errorf("read the git config: %w", err)
	}
	if !strings.Contains("\n"+names, "\nhook."+configHook+".") {
		return nil
	}
	if _, err = configure(dir, "--remove-section", "hook."+configHook); err != nil {
		return fmt.Errorf("remove the %s hook: %w", configHook, err)
	}
	return nil
}

func configure(dir string, args ...string) (string, error) {
	return vcs.RunGit(context.Background(), configTimeout, dir,
		append([]string{"config", "--local"}, args...)...)
}
