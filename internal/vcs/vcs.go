package vcs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitrun"
)

var ErrNoRepository = errors.New("vcs: not a git repository")

type Repository struct {
	root  string
	index string
}

func Open(dir string) (*Repository, error) {
	root, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("open repository: %w: %w", ErrNoRepository, err)
	}
	if root == "" {
		return nil, fmt.Errorf("open repository: %w: empty toplevel", ErrNoRepository)
	}
	return &Repository{root: root, index: gitrun.InheritedIndex(root)}, nil
}

func (repo *Repository) Root() string {
	return repo.root
}

func (repo *Repository) CurrentBranch() (string, error) {
	branch, err := repo.git("branch", "--show-current")
	if err != nil {
		return "", fmt.Errorf("read current branch: %w", err)
	}
	return branch, nil
}

func (repo *Repository) HeadAuthorEpoch() (int64, bool, error) {
	out, err := repo.git("log", "-1", "--format=%at")
	if err != nil {
		if isEmptyRepoError(err) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("read head author epoch: %w", err)
	}
	epoch, err := strconv.ParseInt(out, 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("parse head author epoch %q: %w", out, err)
	}
	return epoch, true, nil
}

func (repo *Repository) RecentSubjects(limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}

	out, err := repo.git("log", "--format=%s", "-n", strconv.Itoa(limit))
	if err != nil {
		if isEmptyRepoError(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read recent subjects: %w", err)
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

type Commit struct {
	Hash    string
	Subject string
	IsRoot  bool
	Files   []NumstatEntry
}

var errBlankRange = errors.New("vcs: blank revision range")

func (repo *Repository) RangeCommits(rng string) ([]Commit, error) {
	const rangeTimeout = 30 * time.Second
	if strings.TrimSpace(rng) == "" {
		return nil, errBlankRange
	}
	// A merge shows no stats without -m, so it carries no files of its own.
	out, err := repo.gitWithin(rangeTimeout, "log", "--reverse", "--numstat", "-z",
		"--no-color", "--no-ext-diff", "--no-textconv", "--find-renames",
		"--format=%x01%H%x1f%P%x1f%s", "--end-of-options", rng,
	)
	if err != nil {
		return nil, fmt.Errorf("read commits in %q: %s", rng, gitReason(err))
	}
	return parseCommitLog(strings.Split(out, "\x00")), nil
}

func parseCommitLog(fields []string) []Commit {
	var (
		commits []Commit
		pending []string
	)
	flush := func() {
		if len(commits) > 0 {
			commits[len(commits)-1].Files = parseNumstat(pending)
		}
		pending = nil
	}
	for _, field := range fields {
		head, isHeader := strings.CutPrefix(field, "\x01")
		if !isHeader {
			if len(pending) == 0 {
				field = strings.TrimPrefix(field, "\n")
			}
			pending = append(pending, field)
			continue
		}
		flush()
		hash, rest, _ := strings.Cut(head, "\x1f")
		parents, subject, _ := strings.Cut(rest, "\x1f")
		commits = append(commits, Commit{Hash: hash, Subject: subject, IsRoot: parents == ""})
	}
	flush()
	return commits
}

type Signature struct{ Name, Email string }

type Message struct {
	Hash      string
	Author    Signature
	Committer Signature
	Text      string
}

func (repo *Repository) RangeMessages(rng string) ([]Message, error) {
	const rangeTimeout = 30 * time.Second
	if strings.TrimSpace(rng) == "" {
		return nil, errBlankRange
	}
	revs, _ := repo.revArgs(rng)
	args := append([]string{
		"log", "--reverse", "-z", "--no-color", "--root", "--no-show-signature",
		"--format=%H%x1f%an%x1f%ae%x1f%cn%x1f%ce%x1f%B",
	}, revs...)
	out, err := repo.gitWithin(rangeTimeout, args...)
	if err != nil {
		return nil, fmt.Errorf("read commit messages in %q: %s", rng, gitReason(err))
	}
	var messages []Message
	for record := range strings.SplitSeq(out, "\x00") {
		message, complete := parseRecord(strings.TrimPrefix(record, "\n"))
		if complete {
			messages = append(messages, message)
		}
	}
	return messages, nil
}

func parseRecord(record string) (Message, bool) {
	var message Message
	var text string
	targets := []*string{
		&message.Hash, &message.Author.Name, &message.Author.Email,
		&message.Committer.Name, &message.Committer.Email, &text,
	}
	fields := strings.SplitN(record, "\x1f", len(targets))
	if len(fields) < len(targets) {
		return Message{}, false
	}
	for at, target := range targets {
		*target = fields[at]
	}
	message.Text = strings.TrimRight(text, "\n")
	return message, true
}
