package vcs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Side int

const (
	Head Side = iota
	Staged
)

func (side Side) String() string {
	if side == Staged {
		return "staged"
	}
	return "HEAD"
}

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
		// A file in a directory that cannot be entered is still there, and a run must name it.
		isClosed := errors.Is(statErr, fs.ErrPermission)
		if !isClosed && (statErr != nil || stat.IsDir()) {
			continue
		}
		files = append(files, entry)
	}
	slices.Sort(files)
	// An unmerged path is listed once per index stage.
	return slices.Compact(files), nil
}

func (repo *Repository) AbsentFiles() ([]string, error) {
	const listTimeout = 30 * time.Second
	const gitlink = "160000 "
	out, err := repo.gitWithin(listTimeout, "ls-files", "-z", "--stage")
	if err != nil {
		return nil, fmt.Errorf("list absent files: %w", err)
	}
	var absent []string
	for entry := range strings.SplitSeq(out, "\x00") {
		fields, file, found := strings.Cut(entry, "\t")
		if !found {
			continue
		}
		disk := filepath.Join(repo.root, filepath.FromSlash(file))
		if strings.HasPrefix(fields, gitlink) {
			disk, file = filepath.Join(disk, ".git"), file+"/"
		}
		if _, statErr := os.Lstat(disk); errors.Is(statErr, fs.ErrNotExist) {
			absent = append(absent, file)
		}
	}
	return absent, nil
}

func (repo *Repository) Entry(side Side, file string) (mode, id string, err error) {
	args := []string{"--literal-pathspecs", "ls-tree", "-z", "HEAD", "--", file}
	idField := 2
	if side == Staged {
		args = []string{"--literal-pathspecs", "ls-files", "-s", "-z", "--", file}
		idField = 1
	}
	var out string
	out, err = repo.git(args...)
	if err != nil {
		return "", "", fmt.Errorf("read %s entry %s: %w", side, file, err)
	}
	mode, id, err = parseEntry(out, file, idField)
	if err != nil {
		return "", "", fmt.Errorf("read %s entry %s: %w", side, file, err)
	}
	return mode, id, nil
}

func (repo *Repository) Dir(side Side, dir string) ([]string, error) {
	entries, err := repo.list(side, dir)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(
		entries,
		func(entry string) bool { return path.Dir(entry) != dir },
	), nil
}

func (repo *Repository) Files(side Side, dir string) ([]string, error) {
	return repo.list(side, dir, "-r")
}

func (repo *Repository) list(side Side, dir string, headFlags ...string) ([]string, error) {
	args := append([]string{"--literal-pathspecs", "ls-tree", "-z", "--name-only"}, headFlags...)
	args = append(args, "HEAD")
	if side == Staged {
		args = []string{"--literal-pathspecs", "ls-files", "-z", "--cached"}
	}
	if dir != "." {
		args = append(args, "--", dir+"/")
	}
	out, err := repo.git(args...)
	if err != nil {
		return nil, fmt.Errorf("list %s dir %s: %w", side, dir, err)
	}
	return slices.DeleteFunc(strings.Split(out, "\x00"), func(entry string) bool {
		return entry == ""
	}), nil
}

func parseEntry(out, want string, idField int) (mode, id string, err error) {
	entries := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	if len(entries) != 1 || entries[0] == "" {
		return "", "", fmt.Errorf("want exactly one entry, got %d", len(entries))
	}
	// ls-tree prints "mode type id" and ls-files -s "mode id stage", so the id field differs.
	meta, got, ok := strings.Cut(entries[0], "\t")
	fields := strings.Fields(meta)
	if !ok || got != want || len(fields) <= idField {
		return "", "", fmt.Errorf("unexpected entry %q", entries[0])
	}
	return fields[0], fields[idField], nil
}

func (repo *Repository) IsTracked(file string) (bool, error) {
	out, err := repo.git("--literal-pathspecs", "ls-files", "-z", "--", file)
	if err != nil {
		return false, fmt.Errorf("read tracked %s: %w", file, err)
	}
	return out != "", nil
}
