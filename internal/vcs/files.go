package vcs

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (repo *Repository) ListFiles() ([]string, error) {
	const listTimeout = 30 * time.Second
	// --exclude-standard also applies the user's global excludesFile and .git/info/exclude.
	// A whole-tree listing on a large repo outlasts the 2s default.
	out, err := repo.gitWithin(
		listTimeout,
		"ls-files",
		"-z",
		"--cached",
		"--others",
		"--exclude-standard",
	)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	var files []string
	for entry := range strings.SplitSeq(out, "\x00") {
		if entry == "" {
			continue
		}
		// ls-files still names a cached file deleted from disk and a
		// submodule gitlink (a directory); neither is a readable file.
		stat, statErr := os.Lstat(filepath.Join(repo.root, filepath.FromSlash(entry)))
		if statErr != nil || stat.IsDir() {
			continue
		}
		files = append(files, entry)
	}
	slices.Sort(files)
	// An unmerged path is listed once per index stage.
	return slices.Compact(files), nil
}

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
