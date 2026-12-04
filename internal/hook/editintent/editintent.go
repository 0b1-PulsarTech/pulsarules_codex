package editintent

import (
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type Kind string

const (
	Rename    Kind = "rename"
	Signature Kind = "signature"
)

const (
	langGo     = "go"
	langPython = "python"

	langTypeScript = "typescript"
	langJavaScript = "javascript"
	langSvelte     = "svelte"
)

type Change struct {
	Kind Kind
	Lang string
	Old  string
	New  string
}

type decl struct {
	Lang  string
	Kind  string
	Scope string
	Name  string
	Sig   string
	Body  string
	Prev  string
	Check string

	IsDefault bool
}

func (item decl) key() string { return item.Kind + "|" + item.Scope + "|" + item.Name }

func (item decl) label() string {
	if item.Scope == "" {
		return item.Name
	}
	return item.Scope + "." + item.Name
}

func Detect(filePath, before, after string) []Change {
	extract := extractorFor(path.Ext(filePath))
	if extract == nil || lexer.IsGeneratedSource([]byte(before)) ||
		lexer.IsGeneratedSource([]byte(after)) {
		return nil
	}
	oldDecls, isOldOK := extract(before)
	newDecls, isNewOK := extract(after)
	if !isOldOK || !isNewOK {
		return nil
	}
	return compare(oldDecls, newDecls)
}

func extractorFor(ext string) func(string) ([]decl, bool) {
	switch ext {
	case ".go":
		return goDecls
	case ".py":
		return pyDecls
	case ".ts", ".tsx", ".mts", ".cts":
		return tsDecls
	case ".js", ".jsx", ".mjs", ".cjs":
		return jsDecls
	case ".svelte":
		return svelteDecls
	}
	return nil
}

func linkPrev(decls []decl) []decl {
	last := map[string]string{}
	for idx := range decls {
		slot := decls[idx].Kind + "|" + decls[idx].Scope
		decls[idx].Prev = last[slot]
		last[slot] = decls[idx].key()
	}
	return decls
}
