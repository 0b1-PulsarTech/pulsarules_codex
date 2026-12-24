package prepush

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const checkoutTimeout = 5 * time.Minute

type Pushed struct {
	*vcs.Repository
	Span Span
}

func (pushed Pushed) CurrentBranch() (string, error) {
	return pushed.Span.Branch, nil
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
		return judge(span.judging(home))
	}
	parent, err := os.MkdirTemp("", "pulsarules-push-*")
	if err != nil {
		return fmt.Errorf("make a checkout dir: %w", err)
	}
	dir := filepath.Join(parent, "tree")
	verdict := visitCheckout(home.Root(), dir, span, judge)
	return errors.Join(verdict, discard(home.Root(), parent, dir))
}

func visitCheckout(root, dir string, span Span, judge func(Pushed) error) error {
	// A post-checkout hook belongs to the user's own checkouts, not to this scratch one.
	if _, err := vcs.RunGit(context.Background(), checkoutTimeout, root,
		"-c", "core.hooksPath="+os.DevNull,
		"worktree", "add", "--quiet", "--detach", dir, span.Tip,
	); err != nil {
		return fmt.Errorf("check out the pushed commit: %w", err)
	}
	checkout, err := vcs.Open(dir)
	if err != nil {
		return fmt.Errorf("open the checkout: %w", err)
	}
	return judge(span.judging(checkout))
}

func (span Span) judging(repo *vcs.Repository) Pushed {
	return Pushed{Repository: repo.ReadingRange(span.Range(), span.Revs()...), Span: span}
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

func discard(root, parent, dir string) error {
	// A failed add leaves no worktree to unregister, so only the directory goes.
	if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
		if _, err := vcs.RunGit(context.Background(), checkoutTimeout, root,
			"worktree", "remove", "--force", dir,
		); err != nil {
			return fmt.Errorf("remove the checkout: %w", err)
		}
	}
	if err := os.RemoveAll(parent); err != nil {
		return fmt.Errorf("remove the checkout dir: %w", err)
	}
	return nil
}
