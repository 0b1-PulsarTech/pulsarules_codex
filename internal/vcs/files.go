package vcs

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Skipped struct {
	Binary    []string
	Truncated []string
}

func (repo *Repository) StreamBlobs(
	oids []string, maxBytes int, visit func(oid string, content []byte),
) (Skipped, error) {
	const batchTimeout = 120 * time.Second
	var skipped Skipped
	if len(oids) == 0 {
		return skipped, nil
	}
	err := repo.batchWithin(batchTimeout, func(stdin io.WriteCloser, stdout io.Reader) error {
		go func() {
			defer func() { _ = stdin.Close() }()
			for _, oid := range oids {
				if _, err := io.WriteString(stdin, oid+"\n"); err != nil {
					return
				}
			}
		}()
		var err error
		skipped, err = streamAnswers(bufio.NewReader(stdout), len(oids), maxBytes, visit)
		return err
	})
	return skipped, err
}

func streamAnswers(
	reader *bufio.Reader, count, maxBytes int, visit func(oid string, content []byte),
) (Skipped, error) {
	var skipped Skipped
	for range count {
		line, err := reader.ReadString('\n')
		if err != nil {
			return skipped, fmt.Errorf("read blob header: %w", err)
		}
		head, ok := parseHeader(line)
		if !ok {
			continue
		}
		if head.kind != "blob" {
			// The body must still be consumed to keep the stream aligned.
			if _, err = reader.Discard(head.size + 1); err != nil {
				return skipped, fmt.Errorf("skip %s body: %w", head.kind, err)
			}
			continue
		}
		// An oversized blob is read up to the cap: a leak on its first lines must still be seen.
		body := make([]byte, min(head.size, maxBytes))
		if _, err = io.ReadFull(reader, body); err != nil {
			return skipped, fmt.Errorf("read blob body: %w", err)
		}
		if _, err = reader.Discard(head.size - len(body) + 1); err != nil {
			return skipped, fmt.Errorf("skip blob rest: %w", err)
		}
		if isOpaque(body) {
			skipped.Binary = append(skipped.Binary, head.oid)
			continue
		}
		if len(body) < head.size {
			skipped.Truncated = append(skipped.Truncated, head.oid)
		}
		visit(head.oid, body)
	}
	return skipped, nil
}

func isOpaque(body []byte) bool {
	// A line scan cannot read a NUL in the sniffed head or a UTF-16 byte order mark.
	const (
		binarySniff = 8 << 10
		high, low   = 0xff, 0xfe
	)
	head := body[:min(len(body), binarySniff)]
	return bytes.IndexByte(head, 0) >= 0 ||
		bytes.HasPrefix(head, []byte{high, low}) || bytes.HasPrefix(head, []byte{low, high})
}

type objectHeader struct {
	oid, kind string
	size      int
}

func parseHeader(line string) (objectHeader, bool) {
	oid, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
	kind, sizeText, found := strings.Cut(rest, " ")
	// A missing or ambiguous object answers without a size and carries no body.
	if !found {
		return objectHeader{}, false
	}
	size, err := strconv.Atoi(sizeText)
	if err != nil {
		return objectHeader{}, false
	}
	return objectHeader{oid: oid, kind: kind, size: size}, true
}

func (repo *Repository) ChangesSince(base string) ([]Change, error) {
	changes, err := repo.changesBetween(base)
	if err != nil {
		return nil, err
	}
	committed, err := repo.changesBetween(base, headRef)
	if err != nil {
		return nil, err
	}
	return repo.restoreClosed(changes, committed), nil
}

func (repo *Repository) restoreClosed(changes, committed []Change) []Change {
	// Git calls a file it cannot reach deleted, or leaves it out, and a run must still name it.
	isClosed := func(path string) bool {
		_, err := os.Lstat(filepath.Join(repo.root, filepath.FromSlash(path)))
		return errors.Is(err, fs.ErrPermission)
	}
	listed := make(map[string]int, len(changes))
	for idx, change := range changes {
		listed[change.Path] = idx
		if change.Staging == 'D' && isClosed(change.Path) {
			changes[idx].Staging = 'M'
		}
	}
	for _, change := range committed {
		idx, isListed := listed[change.Path]
		switch {
		case !isClosed(change.Path):
		case isListed:
			changes[idx] = change
		default:
			changes = append(changes, change)
		}
	}
	return changes
}
