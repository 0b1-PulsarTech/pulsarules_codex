package vcs

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitrun"
)

func (repo *Repository) Blob(side Side, path string) (string, error) {
	ref := "HEAD:" + path
	if side == Staged {
		ref = ":" + path
	}
	out, err := repo.git("show", ref)
	if err != nil {
		return "", fmt.Errorf("read %s blob %s: %w", side, path, err)
	}
	return out, nil
}

const BlobHeadSize = 8 << 10

type BlobRef struct {
	Commit string
	Path   string
}

func (repo *Repository) BlobHeads(refs []BlobRef) (map[BlobRef][]byte, error) {
	return repo.readBlobs(refs, BlobHeadSize)
}

func (repo *Repository) StagedContents(status Status) (map[string][]byte, error) {
	// A commit takes a file the worktree changed again from the index, not from disk.
	var refs []BlobRef
	for _, change := range status.Changes {
		// An untracked or intent-to-add path has nothing in the index to commit.
		if change.Worktree != ' ' && change.Worktree != 'A' && change.Staging != '?' {
			refs = append(refs, BlobRef{Path: change.Path})
		}
	}
	blobs, err := repo.readBlobs(refs, math.MaxInt)
	if err != nil {
		return nil, fmt.Errorf("read staged contents: %w", err)
	}
	contents := make(map[string][]byte, len(blobs))
	for ref, content := range blobs {
		contents[ref.Path] = content
	}
	return contents, nil
}

func (repo *Repository) readBlobs(refs []BlobRef, limit int) (map[BlobRef][]byte, error) {
	const batchTimeout = 30 * time.Second
	// A newline would split the request line, so such a path is left unread.
	asked := make([]BlobRef, 0, len(refs))
	for _, ref := range refs {
		if !strings.Contains(ref.Path+ref.Commit, "\n") {
			asked = append(asked, ref)
		}
	}
	if len(asked) == 0 {
		return map[BlobRef][]byte{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), batchTimeout)
	defer cancel()
	// One cat-file process serves the whole list; a git call per file would not scale.
	//nolint:gosec // G204: fixed subcommand, no shell.
	cmd := exec.CommandContext(ctx, "git", "-C", repo.root, "cat-file", "--batch")
	cmd.Env = gitrun.Call{Dir: repo.root, Index: repo.index}.Environ()
	stdin, stdout, err := startBatch(cmd)
	if err != nil {
		return nil, err
	}
	go feed(stdin, asked)
	heads, readErr := readHeads(bufio.NewReader(stdout), asked, limit)
	if readErr != nil {
		cancel()
	}
	// Once every answer is read the exit status carries nothing more.
	_ = cmd.Wait()
	if readErr != nil {
		return nil, fmt.Errorf("read blobs: %w", readErr)
	}
	return heads, nil
}

func startBatch(cmd *exec.Cmd) (io.WriteCloser, io.Reader, error) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("open cat-file input: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("open cat-file output: %w", err)
	}
	if err = cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("start cat-file: %w", err)
	}
	return stdin, stdout, nil
}

func feed(stdin io.WriteCloser, asked []BlobRef) {
	defer func() { _ = stdin.Close() }()
	for _, ref := range asked {
		if _, err := io.WriteString(stdin, ref.Commit+":"+ref.Path+"\n"); err != nil {
			return
		}
	}
}

func readHeads(
	reader *bufio.Reader, asked []BlobRef, limit int,
) (map[BlobRef][]byte, error) {
	heads := make(map[BlobRef][]byte, len(asked))
	for _, ref := range asked {
		line, err := reader.ReadString('\n')
		if err != nil {
			return heads, fmt.Errorf("read blob header: %w", err)
		}
		// A found blob answers "<oid> blob <size>"; a missing one answers "<spec> missing".
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, " missing") {
			continue
		}
		_, rest, _ := strings.Cut(line, " ")
		kind, sizeText, _ := strings.Cut(rest, " ")
		if sizeText == "" {
			continue
		}
		size, err := strconv.Atoi(sizeText)
		if err != nil {
			return heads, fmt.Errorf("parse %s size %q: %w", kind, sizeText, err)
		}
		if kind != "blob" {
			// A tree or gitlink answer still carries a body; skipping only its header would desync the batch.
			if _, err = reader.Discard(size + 1); err != nil {
				return heads, fmt.Errorf("skip %s body: %w", kind, err)
			}
			continue
		}
		head := make([]byte, min(size, limit))
		if _, err = io.ReadFull(reader, head); err != nil {
			return heads, fmt.Errorf("read blob body: %w", err)
		}
		// The rest of the blob plus the trailing newline must be consumed to keep the stream aligned.
		if _, err = reader.Discard(size - len(head) + 1); err != nil {
			return heads, fmt.Errorf("skip blob rest: %w", err)
		}
		heads[ref] = head
	}
	return heads, nil
}

func (repo *Repository) batchWithin(
	timeout time.Duration, run func(stdin io.WriteCloser, stdout io.Reader) error,
) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	//nolint:gosec // G204: fixed subcommand, no shell.
	cmd := exec.CommandContext(ctx, "git", "-C", repo.root, "cat-file", "--batch")
	cmd.Env = gitrun.Call{Dir: repo.root, Index: repo.index}.Environ()
	stdin, stdout, err := startBatch(cmd)
	if err != nil {
		return err
	}
	runErr := run(stdin, stdout)
	if runErr != nil {
		cancel()
	}
	_ = cmd.Wait()
	return runErr
}
