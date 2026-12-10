package family

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const Dir = "families"

type Splitter func(raw []byte) (meta []byte, body string, err error)

func Read(standards fs.FS, split Splitter) ([]Family, error) {
	entries, err := fs.ReadDir(standards, Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", Dir, err)
	}
	var out []Family
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		fam, buildErr := readFamily(standards, split, entry.Name())
		if buildErr != nil {
			return nil, fmt.Errorf("family %q: %w", entry.Name(), buildErr)
		}
		out = append(out, fam)
	}
	return out, nil
}

func sourceOf(standards fs.FS, split Splitter, file string) (Source, error) {
	raw, err := fs.ReadFile(standards, file)
	if err != nil {
		return Source{}, fmt.Errorf("read %q: %w", file, err)
	}
	meta, body, err := split(raw)
	if err != nil {
		return Source{}, fmt.Errorf("frontmatter %q: %w", file, err)
	}
	lines := strings.Count(string(raw), "\n") - strings.Count(body, "\n")
	return Source{Meta: meta, Body: body, FirstLine: lines + 1}, nil
}

func readFamily(standards fs.FS, split Splitter, name string) (Family, error) {
	dir := path.Join(Dir, name)
	src, err := sourceOf(standards, split, path.Join(dir, "base.md"))
	if err != nil {
		return Family{}, err
	}
	base, err := ParseBase(path.Join(dir, "base.md"), src)
	if err != nil {
		return Family{}, err
	}
	if base.Family != name {
		return Family{}, fmt.Errorf("family %q in a directory named %q", base.Family, name)
	}
	entries, err := fs.ReadDir(standards, dir)
	if err != nil {
		return Family{}, fmt.Errorf("read %q: %w", dir, err)
	}
	var files []LangFile
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !slices.Contains(base.Languages, entry.Name()) {
			return Family{}, fmt.Errorf("language folder %q is not listed in base.md", entry.Name())
		}
		found, langErr := readLangFiles(
			standards,
			split,
			path.Join(dir, entry.Name()),
			entry.Name(),
		)
		if langErr != nil {
			return Family{}, langErr
		}
		files = append(files, found...)
	}
	return Build(base, files)
}

func readLangFiles(standards fs.FS, split Splitter, dir, lang string) ([]LangFile, error) {
	entries, err := fs.ReadDir(standards, dir)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", dir, err)
	}
	var files []LangFile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") ||
			name == "README.md" || strings.HasSuffix(name, ".examples.md") ||
			strings.HasSuffix(name, ".recipe.md") {
			continue
		}
		file := path.Join(dir, name)
		src, srcErr := sourceOf(standards, split, file)
		if srcErr != nil {
			return nil, srcErr
		}
		doc, parseErr := ParseLang(file, src)
		if parseErr != nil {
			return nil, parseErr
		}
		files = append(
			files,
			LangFile{
				Lang: lang, Doc: doc,
				Examples: readCompanion(standards, file, ".examples.md"),
				Recipe:   readCompanion(standards, file, ".recipe.md"),
			},
		)
	}
	return files, nil
}

func readCompanion(standards fs.FS, file, suffix string) *Document {
	companion := strings.TrimSuffix(file, ".md") + suffix
	raw, err := fs.ReadFile(standards, companion)
	if err != nil {
		return nil
	}
	return &Document{Path: companion, Text: string(raw)}
}
