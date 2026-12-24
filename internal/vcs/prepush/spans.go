package prepush

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const gitTimeout = 30 * time.Second

var ErrMalformedRef = errors.New("prepush: malformed ref update")

type Span struct {
	Base   string
	Tip    string
	Branch string
}

func (span Span) Range() string {
	return span.Base + ".." + span.Tip
}

type update struct {
	localSHA  string
	remoteRef string
	remoteSHA string
}

func Spans(repo *vcs.Repository, remote string, refs io.Reader) ([]Span, error) {
	var spans []Span
	lines := bufio.NewScanner(refs)
	for lines.Scan() {
		pushed, err := parseUpdate(lines.Text())
		if err != nil {
			return nil, err
		}
		span, isJudged, err := pushed.span(repo, remote)
		if err != nil {
			return nil, err
		}
		if isJudged {
			spans = append(spans, span)
		}
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read ref updates: %w", err)
	}
	return distinct(spans), nil
}

func parseUpdate(line string) (update, error) {
	const fieldCount = 4
	fields := strings.Fields(line)
	if len(fields) < fieldCount {
		return update{}, fmt.Errorf("%w: %q", ErrMalformedRef, line)
	}
	// The local ref is the revision as typed, which may hold spaces; the other three cannot.
	tail := fields[len(fields)-fieldCount+1:]
	return update{localSHA: tail[0], remoteRef: tail[1], remoteSHA: tail[2]}, nil
}

func (pushed update) span(repo *vcs.Repository, remote string) (Span, bool, error) {
	if isZero(pushed.localSHA) {
		return Span{}, false, nil
	}
	// A tag may name a tree or a blob, which holds no commit to judge.
	tip, isCommit, err := commitOf(repo.Root(), pushed.localSHA)
	if err != nil || !isCommit {
		return Span{}, false, err
	}
	base, err := pushed.base(repo, remote, tip)
	if err != nil {
		return Span{}, false, err
	}
	branch, isBranch := strings.CutPrefix(pushed.remoteRef, "refs/heads/")
	if !isBranch {
		branch = ""
	}
	// Only a branch name is left to judge when nothing new is sent.
	return Span{Base: base, Tip: tip, Branch: branch}, isBranch || base != tip, nil
}

func (pushed update) base(repo *vcs.Repository, remote, tip string) (string, error) {
	// A forced push may replace a commit this clone never fetched.
	if !isZero(pushed.remoteSHA) {
		commit, isKnown, err := commitOf(repo.Root(), pushed.remoteSHA)
		if err != nil || isKnown {
			return commit, err
		}
	}
	var best vcs.Base
	for _, name := range []string{"HEAD", "main", "master", "develop"} {
		base, err := repo.BaseBetween("refs/remotes/"+remote+"/"+name, tip)
		if errors.Is(err, vcs.ErrNoBase) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("find the base on %s: %w", remote, err)
		}
		if best.Commit == "" || base.Commits < best.Commits {
			best = base
		}
	}
	if best.Commit != "" {
		return best.Commit, nil
	}
	// With no trunk on the remote every commit is new to it, and the empty tree bounds them all.
	empty, err := vcs.RunGit(context.Background(), gitTimeout, repo.Root(),
		"hash-object", "-t", "tree", os.DevNull)
	if err != nil {
		return "", fmt.Errorf("name the empty tree: %w", err)
	}
	return empty, nil
}

func commitOf(root, rev string) (string, bool, error) {
	commit, err := vcs.RunGit(context.Background(), gitTimeout, root,
		"rev-parse", "--verify", "--quiet", "--end-of-options", rev+"^{commit}")
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("resolve pushed object: %w", err)
	}
	return commit, true, nil
}

func isZero(sha string) bool {
	return strings.Trim(sha, "0") == ""
}

func distinct(spans []Span) []Span {
	kept := make([]Span, 0, len(spans))
	for _, span := range spans {
		// A tag pushed beside the branch that holds it adds nothing to judge.
		isCovered := span.Branch == "" && slices.ContainsFunc(spans, func(other Span) bool {
			return other.Branch != "" && other.Range() == span.Range()
		})
		if !isCovered && !slices.Contains(kept, span) {
			kept = append(kept, span)
		}
	}
	return kept
}
