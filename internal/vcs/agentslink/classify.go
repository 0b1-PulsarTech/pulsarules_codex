package agentslink

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type State string

const (
	StateLink    State = "link"
	StateLinked  State = "linked"
	StateOwnFile State = "own-file"
	StateRelink  State = "relink"
	StateSkipped State = "skipped"
)

type Link struct {
	Path, Target, Detail string
	State                State
}

func (found project) classify(ctx context.Context, root, rel string) (link Link, isShown bool) {
	source := filepath.Join(found.main, filepath.FromSlash(rel))
	link = Link{Path: filepath.Join(root, filepath.FromSlash(rel)), Target: source}
	skipped := func(detail string) (Link, bool) {
		link.State, link.Detail = StateSkipped, detail
		return link, true
	}
	wanted, err := os.Stat(source)
	if errors.Is(err, fs.ErrNotExist) && !found.isListed[rel] {
		return link, false
	}
	if err != nil || !wanted.Mode().IsRegular() {
		return skipped("the main checkout has no " + rel)
	}
	dir := filepath.Dir(link.Path)
	actual, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return skipped("its folder is missing on this branch")
	}
	// Writing through a linked folder would land outside the worktree.
	if actual != dir {
		return skipped("its folder is a link")
	}
	there, err := os.Lstat(link.Path)
	switch {
	case errors.Is(err, fs.ErrNotExist) && !found.isListed[rel]:
		return skipped(rel + " is not in the pulsarules exclude block: run install")
	case errors.Is(err, fs.ErrNotExist):
		link.State, link.Detail = judgeMissing(ctx, root, rel)
	case err != nil:
		return skipped(err.Error())
	case there.Mode()&fs.ModeSymlink == 0:
		link.State, link.Detail = StateOwnFile, compare(link.Path, source)
	default:
		link.State, link.Detail = judgeLink(link.Path, wanted)
		if link.State == StateRelink && !found.mayRelink(ctx, root, rel) {
			link.State = StateOwnFile
		}
	}
	return link, true
}

func judgeMissing(ctx context.Context, root, rel string) (state State, detail string) {
	if isTracked(ctx, root, rel) {
		return StateOwnFile, "this branch tracks it"
	}
	if _, err := vcs.RunGit(ctx, 0, root, "check-ignore", "-q", "--", "./"+rel); err != nil {
		return StateSkipped, "git does not ignore it here: a .gitignore brings it back"
	}
	return StateLink, ""
}

func (found project) mayRelink(ctx context.Context, root, rel string) bool {
	// The trigger prints nothing, so a broken link it replaced would be lost unsaid.
	return found.scope == ScopeAll && found.isListed[rel] && !isTracked(ctx, root, rel)
}

func compare(path, source string) string {
	own, ownErr := os.ReadFile(filepath.Clean(path))
	main, mainErr := os.ReadFile(filepath.Clean(source))
	if ownErr != nil || mainErr != nil || bytes.Equal(own, main) {
		return ""
	}
	return "differs from the main file"
}

func judgeLink(path string, wanted fs.FileInfo) (state State, detail string) {
	reached, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		// The old target is said, so a link to an unplugged disk can be made again.
		old, readErr := os.Readlink(path)
		if readErr != nil {
			return StateOwnFile, readErr.Error()
		}
		return StateRelink, "broken link to " + old
	}
	if err != nil || !os.SameFile(reached, wanted) {
		return StateOwnFile, "a link of your own"
	}
	return StateLinked, ""
}

func isTracked(ctx context.Context, root, rel string) bool {
	out, err := vcs.RunGit(ctx, 0, root, "ls-files", "-z", "--", ":(literal)"+rel)
	// While git cannot answer the file is left alone.
	return err != nil || out != ""
}
