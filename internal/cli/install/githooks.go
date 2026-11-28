package install

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/githook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func resolveGitHooks(cmd *Command) ([]string, error) {
	hooks := ordered.Dedupe(cmd.gitHooks)
	if cmd.noGitHooks {
		// Moot with --no-git-hooks: nothing is installed, so a bad name is harmless.
		return hooks, nil
	}
	if err := validateGitHooks(hooks); err != nil {
		return nil, err
	}
	if err := cmd.tuning.Validate(); err != nil {
		return nil, err
	}
	return hooks, nil
}

func validateGitHooks(hooks []string) error {
	valid := githook.HookNames()
	for _, name := range hooks {
		if !slices.Contains(valid, name) {
			return fmt.Errorf("invalid --git-hooks %q (want %s)", name, strings.Join(valid, "|"))
		}
	}
	return nil
}

func installPostTargets(cmd *Command, cfg installConfig) error {
	if cfg.global {
		// Git hooks and the hook binary live in a repository's .git, not in a home directory.
		if !cmd.noGitHooks {
			_, _ = fmt.Println("git hooks are per repository; skipped under --global")
		}
		return nil
	}
	if !cmd.noGitHooks {
		rpt, hookErr := install.Git(cfg.absBase, cfg.gitHooks, githook.Options{
			TypographicSeverity: cmd.tuning.TypographicSeverity,
			BranchExtraTypes:    cmd.tuning.BranchExtraTypes,
		})
		rpt.Print(os.Stdout, os.Stderr)
		if hookErr != nil {
			printWarning(os.Stderr, "git hooks", hookErr)
		}
	}

	// The binary is copied even with --no-git-hooks.
	binaryErr := githook.InstallBinary(cfg.absBase)
	if binaryErr != nil {
		printWarning(os.Stderr, "binary", binaryErr)
	} else {
		_, _ = fmt.Println("installed governance binary")
	}

	return nil
}

func excludeInstalled(cmd *Command, cfg installConfig) installConfig {
	if cfg.global {
		return cfg
	}
	// Written before any target so a failure can still switch this run to gitignore files.
	note, err := gitexclude.Add(
		cfg.absBase,
		gitexclude.Plan{Targets: cmd.targets(), NoMCP: cmd.noMCP},
	)
	if err != nil {
		printWarning(os.Stderr, "git exclude", err)
		if cfg.ignore == gitignore.ModeExclude {
			// Without a writable exclude file nothing would be ignored, so .gitignore files take over.
			_, _ = fmt.Println(
				"git exclude is not writable; falling back to gitignore for this run",
			)
			cfg.ignore = gitignore.ModeGitignore
		}
		return cfg
	}
	if note != "" {
		_, _ = fmt.Println(note)
	}
	return cfg
}

type ignoreInFlag struct{ target *string }

func (value ignoreInFlag) String() string {
	if value.target == nil {
		return ""
	}
	return *value.target
}

func (value ignoreInFlag) Set(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w %q: want auto, exclude or gitignore", gitignore.ErrUnknownMode, raw)
	}
	*value.target = raw
	return nil
}

func (cmd *Command) bindIgnoreIn(fs *flag.FlagSet) {
	cmd.ignoreIn = "auto"
	fs.Var(
		ignoreInFlag{target: &cmd.ignoreIn},
		"ignore-in",
		"where ignore entries go: `auto|exclude|gitignore`; auto and exclude write .git/info/exclude "+
			"inside a git work tree and never touch a tracked .gitignore; gitignore writes "+
			".gitignore files (auto uses it outside git; --global always does)",
	)
}

func resolveIgnoreMode(cmd *Command, absBase string) (gitignore.Mode, error) {
	scope := gitignore.Scope{InRepo: gitexclude.InWorkTree(absBase), Global: cmd.global}
	mode, err := gitignore.ParseMode(cmd.ignoreIn, scope)
	if err != nil {
		return gitignore.ModeGitignore, fmt.Errorf("--ignore-in: %w", err)
	}
	if cmd.ignoreIn == "exclude" && mode == gitignore.ModeGitignore {
		_, _ = fmt.Println("--ignore-in exclude fell back to gitignore: no git work tree here")
	}
	return mode, nil
}
