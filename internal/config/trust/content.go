package trust

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var errNotRegular = errors.New("not a regular file")

func argDigests(root, dir string, run []string) []string {
	realRoot, err := filepath.EvalSymlinks(root)
	if root == "" || err != nil {
		return make([]string, len(run))
	}
	sums := make([]string, 0, len(run))
	for _, arg := range run {
		sums = append(sums, fileDigest(realRoot, filepath.Join(root, dir), arg))
	}
	return sums
}

func fileDigest(realRoot, workDir, arg string) string {
	if arg == "" {
		return ""
	}
	path := arg
	if !filepath.IsAbs(path) {
		path = filepath.Join(workDir, path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	rel, isInside := insideRel(realRoot, resolved)
	// Opening a fifo would block, so only a file already seen as regular is opened.
	if stat, statErr := os.Stat(resolved); !isInside || statErr != nil || !stat.Mode().IsRegular() {
		return ""
	}
	sum, err := contentSum(realRoot, rel)
	if err != nil {
		return ""
	}
	return sum
}

func insideRel(realRoot, resolved string) (string, bool) {
	rel, err := filepath.Rel(realRoot, resolved)
	isOutside := err != nil || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator))
	return rel, !isOutside
}

func contentSum(realRoot, rel string) (sum string, err error) {
	var file *os.File
	file, err = os.OpenInRoot(realRoot, rel)
	if err != nil {
		return "", fmt.Errorf("open: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	var stat os.FileInfo
	if stat, err = file.Stat(); err != nil {
		return "", fmt.Errorf("stat: %w", err)
	}
	if !stat.Mode().IsRegular() {
		return "", errNotRegular
	}
	hash := sha256.New()
	if _, err = io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
