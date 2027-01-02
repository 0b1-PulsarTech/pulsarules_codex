package detect

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Unseen struct {
	Set Set
	// IsPartial: some of the tree cannot be read here, so an absent language proves nothing.
	IsPartial bool
}

type unseenScan struct {
	root      string
	opts      Options
	seen      map[string]bool
	hasMarker bool
	found     []Language
	isPartial bool
}

func FindUnseen(root string, opts Options, absent []string) (Unseen, error) {
	listed, err := listFiles(root, opts)
	if err != nil {
		return Unseen{}, err
	}
	scan := unseenScan{
		root: root, opts: opts, seen: make(map[string]bool, len(listed.files)),
		hasMarker: !classify(listed.files, opts.MaxDepth, listed.reach).Set.Empty(),
		isPartial: listed.isIncomplete,
	}
	for _, file := range listed.files {
		// Detect saw such a file and let it decide nothing, which is no reason to remove a skill.
		scan.seen[file] = !isAside(file)
	}
	for _, file := range absent {
		if opts.ListSkips.SkipsPath(file) {
			continue
		}
		// A trailing slash names a submodule with nothing checked out.
		scan.isPartial = scan.isPartial || strings.HasSuffix(file, "/")
		scan.noteMarker(file)
		scan.noteSource(file)
	}
	if err = fs.WalkDir(os.DirFS(root), ".", scan.visit); err != nil {
		return Unseen{}, fmt.Errorf("walk %q: %w", root, err)
	}
	return Unseen{Set: NewSet(scan.found...), IsPartial: scan.isPartial}, nil
}

func (scan *unseenScan) visit(file string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil && file == "." {
		return walkErr
	}
	name := path.Base(file)
	if file != "." && (strings.HasPrefix(name, ".") || scan.opts.ListSkips.SkipsDir(name)) {
		if walkErr == nil && entry.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	if walkErr != nil || scan.isLinkedDir(file, entry) {
		scan.isPartial = true
		return nil //nolint:nilerr // the gap is recorded; keep walking.
	}
	if entry.IsDir() || scan.seen[file] {
		return nil
	}
	scan.noteMarker(file)
	// Only the walk skips these names, as build output; a module inside is still a module.
	if !scan.opts.WalkSkips.SkipsPath(file) {
		scan.noteSource(file)
	}
	return nil
}

func (scan *unseenScan) isLinkedDir(file string, entry fs.DirEntry) bool {
	if entry.Type()&fs.ModeSymlink == 0 {
		return false
	}
	stat, err := os.Stat(filepath.Join(scan.root, filepath.FromSlash(file)))
	return err == nil && stat.IsDir()
}

func (scan *unseenScan) noteMarker(file string) {
	for _, rule := range markerRules() {
		if slices.Contains(rule.names, path.Base(file)) {
			scan.found = append(scan.found, rule.lang)
		}
	}
}

func (scan *unseenScan) noteSource(file string) {
	// A loose source never outranks a marker, here as in Detect.
	if scan.hasMarker {
		return
	}
	ext := strings.ToLower(path.Ext(file))
	for _, rule := range markerRules() {
		if slices.Contains(language.Extensions(rule.lang), ext) && !isToolingConfig(rule, file) {
			scan.found = append(scan.found, rule.lang)
		}
	}
}
