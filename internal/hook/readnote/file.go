package readnote

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func sourceLines(path string, limit int) (lines int, lang string, ok bool) {
	ext := strings.ToLower(filepath.Ext(path))
	if !slices.Contains(language.SourceExtensions(), ext) {
		return 0, "", false
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return 0, "", false
	}
	defer func() { _ = file.Close() }()
	stat, err := file.Stat()
	// A line takes at least one byte, so a file this small cannot exceed the limit.
	if err != nil || !stat.Mode().IsRegular() || stat.Size() <= int64(limit) {
		return 0, "", false
	}
	total, err := countLines(file)
	if err != nil {
		return 0, "", false
	}
	return total, string(language.ForExtension(ext).ID), true
}

func countLines(reader io.Reader) (int, error) {
	const maxBytes = 32 << 20
	text, err := io.ReadAll(io.LimitReader(reader, maxBytes))
	if err != nil {
		return 0, fmt.Errorf("read source: %w", err)
	}
	total := bytes.Count(text, []byte{'\n'})
	if len(text) > 0 && text[len(text)-1] != '\n' {
		total++
	}
	return total, nil
}

func inLinkedWorktree(path string) bool {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		marker := filepath.Join(dir, ".git")
		if stat, err := os.Lstat(marker); err == nil {
			return !stat.IsDir() && pointsAtWorktree(marker)
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}

func pointsAtWorktree(marker string) bool {
	body, err := os.ReadFile(filepath.Clean(marker))
	if err != nil {
		return false
	}
	target, found := strings.CutPrefix(strings.TrimSpace(string(body)), "gitdir:")
	if !found {
		return false
	}
	return filepath.Base(filepath.Dir(strings.TrimSpace(target))) == "worktrees"
}

func shellQuote(path string) string {
	const plain = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./-+=:@%,"
	if path != "" && strings.Trim(path, plain) == "" {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
