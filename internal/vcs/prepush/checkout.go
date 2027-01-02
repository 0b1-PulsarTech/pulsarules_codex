package prepush

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process/cleanup"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/githook"
)

const (
	checkoutTimeout = 5 * time.Minute
	checkoutPrefix  = "pulsarules-push-"
	checkoutDir     = "tree"
)

type Pushed struct {
	*vcs.Repository
	Span Span
	home string
}

func (pushed Pushed) CurrentBranch() (string, error) {
	return pushed.Span.Branch, nil
}

func (pushed Pushed) Adopt(file string) error {
	// An untracked file of the worktree that the judging needs, such as a linter config.
	local, err := filepath.Rel(pushed.home, file)
	if file == "" || err != nil || !filepath.IsLocal(local) {
		return nil
	}
	// A root keeps a symlink in the pushed commit from steering the write outside the checkout.
	checkout, err := os.OpenRoot(pushed.Root())
	if err != nil {
		return fmt.Errorf("open the checkout: %w", err)
	}
	defer func() { _ = checkout.Close() }()
	_, err = checkout.Lstat(local)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check the checkout file: %w", err)
	}
	content, err := os.ReadFile(filepath.Clean(file))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the worktree file: %w", err)
	}
	if err = checkout.MkdirAll(filepath.Dir(local), 0o700); err != nil {
		return fmt.Errorf("make the checkout dir: %w", err)
	}
	if err = checkout.WriteFile(local, content, 0o600); err != nil {
		return fmt.Errorf("write the checkout file: %w", err)
	}
	return nil
}

func Each(home *vcs.Repository, remote string, refs io.Reader, judge func(Pushed) error) error {
	spans, err := Spans(home, remote, refs)
	if err != nil {
		return err
	}
	verdicts := make([]error, 0, len(spans))
	for _, span := range spans {
		verdicts = append(verdicts, visit(home, span, judge))
	}
	return errors.Join(verdicts...)
}

func visit(home *vcs.Repository, span Span, judge func(Pushed) error) error {
	isAtTip, err := holds(home, span.Tip)
	if err != nil {
		return err
	}
	if isAtTip {
		return judge(span.judging(home, home.Root()))
	}
	return inCheckout(home, span, judge)
}

func AtCommit(home *vcs.Repository, commit string, judge func(Pushed) error) error {
	return inCheckout(home, Span{Tip: commit}, judge)
}

func inCheckout(home *vcs.Repository, span Span, judge func(Pushed) error) error {
	sweepDeadCheckouts(home.Root())
	// The owner's pid in the name lets a later run tell a dead run's leftover from a live one.
	parent, err := os.MkdirTemp("", fmt.Sprintf("%s%d-*", checkoutPrefix, os.Getpid()))
	if err != nil {
		return fmt.Errorf("make a checkout dir: %w", err)
	}
	dir := filepath.Join(parent, checkoutDir)
	var discarded error
	release := cleanup.OnSignal(func() { discarded = discard(home.Root(), dir) })
	verdict := visitCheckout(home.Root(), dir, span, judge)
	release()
	return errors.Join(verdict, discarded)
}

func visitCheckout(root, dir string, span Span, judge func(Pushed) error) error {
	// Post-checkout hooks are for the user's own checkouts; ours from config is switched off by name.
	if _, err := vcs.RunGit(context.Background(), checkoutTimeout, root,
		"-c", "core.hooksPath="+os.DevNull, "-c", githook.DisableConfigHook,
		"worktree", "add", "--quiet", "--detach", dir, span.Tip,
	); err != nil {
		return fmt.Errorf("check out the commit: %w", err)
	}
	checkout, err := vcs.Open(dir)
	if err != nil {
		return fmt.Errorf("open the checkout: %w", err)
	}
	return judge(span.judging(checkout, root))
}

func (span Span) judging(repo *vcs.Repository, home string) Pushed {
	return Pushed{
		Repository: repo.ReadingRange(span.Range(), span.Revs()...),
		Span:       span,
		home:       home,
	}
}

func holds(home *vcs.Repository, tip string) (bool, error) {
	head, hasHead, err := commitOf(home.Root(), "HEAD")
	if err != nil || !hasHead || head != tip {
		return false, err
	}
	status, err := home.WorktreeStatus()
	if err != nil {
		return false, fmt.Errorf("compare the worktree with the pushed commit: %w", err)
	}
	return status.IsClean(), nil
}

func discard(root, dir string) error {
	// A failed add leaves no worktree to unregister, so only the directory goes.
	if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
		if err := unregister(root, dir); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(filepath.Dir(dir)); err != nil {
		return fmt.Errorf("remove the checkout dir: %w", err)
	}
	return nil
}

func unregister(root, dir string) error {
	if _, err := vcs.RunGit(context.Background(), checkoutTimeout, root,
		"worktree", "remove", "--force", dir,
	); err != nil {
		return fmt.Errorf("remove the checkout: %w", err)
	}
	return nil
}
