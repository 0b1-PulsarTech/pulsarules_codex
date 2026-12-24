package prepush

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const gitTimeout = 30 * time.Second

var ErrMalformedRef = errors.New("prepush: malformed ref update")

type Span struct {
	Tip     string
	Branch  string
	Commits int
	// What the remote holds: its commit for this ref, and the rev-list option naming its refs.
	RemoteTip  string
	RemoteRefs string
}

func (span Span) Range() string {
	return "pushed:" + span.Tip
}

func (span Span) Revs() []string {
	revs := []string{span.Tip, "--not"}
	if span.RemoteTip != "" {
		revs = append(revs, span.RemoteTip)
	}
	return append(revs, strings.Fields(span.RemoteRefs)...)
}

type update struct {
	localSHA  string
	remoteRef string
	remoteSHA string
}

func Spans(repo *vcs.Repository, remote string, refs io.Reader) ([]Span, error) {
	held, err := remoteRefs(repo.Root(), remote)
	if err != nil {
		return nil, err
	}
	var spans []Span
	lines := bufio.NewScanner(refs)
	for lines.Scan() {
		pushed, parseErr := parseUpdate(lines.Text())
		if parseErr != nil {
			return nil, parseErr
		}
		span, isJudged, spanErr := pushed.span(repo.Root(), held)
		if spanErr != nil {
			return nil, spanErr
		}
		if isJudged {
			spans = append(spans, span)
		}
	}
	if err = lines.Err(); err != nil {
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

func (pushed update) span(root, held string) (Span, bool, error) {
	if isZero(pushed.localSHA) {
		return Span{}, false, nil
	}
	// A tag may name a tree or a blob, which holds no commit to judge.
	tip, isCommit, err := commitOf(root, pushed.localSHA)
	if err != nil || !isCommit {
		return Span{}, false, err
	}
	branch, isBranch := strings.CutPrefix(pushed.remoteRef, "refs/heads/")
	if !isBranch {
		branch = ""
	}
	span := Span{Tip: tip, Branch: branch, RemoteRefs: held}
	// A forced push may replace a commit this clone never fetched.
	if !isZero(pushed.remoteSHA) {
		commit, isKnown, remoteErr := commitOf(root, pushed.remoteSHA)
		if remoteErr != nil {
			return Span{}, false, remoteErr
		}
		if isKnown {
			span.RemoteTip = commit
		}
	}
	count, err := vcs.RunGit(context.Background(), gitTimeout, root,
		append([]string{"rev-list", "--count"}, span.Revs()...)...)
	if err != nil {
		return Span{}, false, fmt.Errorf("count the commits to push: %w", err)
	}
	if span.Commits, err = strconv.Atoi(count); err != nil {
		return Span{}, false, fmt.Errorf("read the commit count: %w", err)
	}
	// Only a branch name is left to judge when nothing new is sent.
	return span, isBranch || span.Commits > 0, nil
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
			return other.Branch != "" && other.Tip == span.Tip && other.Commits == span.Commits
		})
		if !isCovered && !slices.Contains(kept, span) {
			kept = append(kept, span)
		}
	}
	return kept
}
