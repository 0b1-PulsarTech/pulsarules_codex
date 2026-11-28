package language

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

const containerExt = ".dockerfile"

type Language struct {
	ID       ID
	Comments lexer.CommentSyntax

	extensions    []string
	isConfig      bool
	strings       lexer.StringSyntax
	prose         lexer.StringSyntax
	regions       func(src string) []sfc.Region
	astral        string
	packageClause func(line string) bool
}

func ForExtension(ext string) Language {
	ext = strings.ToLower(ext)
	for _, lang := range languages() {
		if slices.Contains(lang.extensions, ext) {
			return lang
		}
	}
	return Language{}
}

func Extensions(ids ...ID) []string {
	var exts []string
	for _, lang := range languages() {
		if slices.Contains(ids, lang.ID) {
			exts = append(exts, lang.extensions...)
		}
	}
	return exts
}

func SourceExtensions() []string {
	var exts []string
	for _, lang := range languages() {
		if !lang.isConfig {
			exts = append(exts, lang.extensions...)
		}
	}
	return exts
}

func (lang Language) IsPackageClause(line string) bool {
	return lang.packageClause != nil && lang.packageClause(line)
}

func Extension(file string) string {
	// Container build files carry no real extension, so the base name keys them.
	base := strings.ToLower(path.Base(file))
	// BuildKit names a build's ignore file <dockerfile-name>.dockerignore.
	if path.Ext(base) == ".dockerignore" {
		return ".dockerignore"
	}
	if isContainerFile(base) {
		return containerExt
	}
	return path.Ext(base)
}

func isContainerFile(base string) bool {
	// A suffix that is itself a known file type (Dockerfile.md, dockerfile.go) keeps that type.
	for _, stem := range []string{"dockerfile", "containerfile"} {
		suffix, found := strings.CutPrefix(base, stem)
		if found && (suffix == "" || isContainerSuffix(suffix)) {
			return true
		}
		if strings.HasSuffix(base, "."+stem) {
			return true
		}
	}
	return false
}

func isContainerSuffix(suffix string) bool {
	if !strings.HasPrefix(suffix, ".") {
		return false
	}
	known := ForExtension(path.Ext(suffix)).ID != ""
	return !known && !slices.Contains([]string{".md", ".markdown", ".dockerignore"}, suffix)
}
