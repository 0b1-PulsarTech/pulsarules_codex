package clock

import (
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/importresolve"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type referrer struct {
	index importresolve.Index
}

func newReferrer(ctx *pass.Context, lang language.ID, paths []string) referrer {
	if lang != language.Python && !lang.IsScriptFamily() {
		return referrer{}
	}
	read := func(string) ([]byte, bool) { return nil, false }
	if ctx.Sources != nil {
		read = ctx.Sources.Read
	}
	return referrer{index: importresolve.New(paths, read)}
}

func sameFamily(left, right language.ID) bool {
	return left == right || (left.IsScriptFamily() && right.IsScriptFamily())
}

func (ref referrer) refersTo(
	file *syntax.File,
	call syntax.Call,
	def *syntax.File,
	name string,
) bool {
	if call.Name != name {
		return false
	}
	switch {
	case def.Language == language.Go:
		return call.Package == "" && call.Receiver == "" &&
			path.Dir(file.Path) == path.Dir(def.Path) && file.Package == def.Package
	case call.Package == "":
		return call.Receiver == "" && file.Path == def.Path
	case def.Language == language.Dart:
		return path.Base(strings.Trim(call.Package, "'\"")) == path.Base(def.Path)
	}
	target, found := ref.index.Resolve(file.Path, file.Language, call.Package)
	return found && target == def.Path
}
