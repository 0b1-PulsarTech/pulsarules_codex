package docs

import (
	"bytes"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *walk) module(root *ts.Node) {
	doc := run.firstString(root)
	if doc == nil {
		return
	}
	body, isDoc := unquote(doc.Text(run.source))
	if !isDoc {
		return
	}
	// A program that prints its own docstring needs it.
	isPrinted := readsOwnDoc(run.source)
	run.out = append(run.out, syntax.DocSite{
		Symbol: "module",
		Kind:   syntax.DocModule,
		Line:   int(doc.StartPoint().Row) + 1,
		Exempt: isPrinted || isExempt(body),
	})
}

func readsOwnDoc(source []byte) bool {
	const name = "__doc__"
	for {
		idx := bytes.Index(source, []byte(name))
		if idx < 0 {
			return false
		}
		if idx == 0 || !bytes.ContainsRune([]byte(".\"'`"), rune(source[idx-1])) {
			return true
		}
		source = source[idx+len(name):]
	}
}
