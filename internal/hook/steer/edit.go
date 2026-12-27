package steer

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/editintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Replacement struct {
	Old, New string
	All      bool
}

type EditRequest struct {
	CWD, Path    string
	Replacements []Replacement
	Content      string
	IsWrite      bool
	WholeFile    bool
}

type EditNotice struct {
	Change editintent.Change
	Row    Row
	Server string
}

func (req EditRequest) after(before string) (string, bool) {
	if req.IsWrite {
		return req.Content, true
	}
	if len(req.Replacements) == 0 {
		return before, false
	}
	text := before
	for _, repl := range req.Replacements {
		apply := editintent.Apply
		if repl.All {
			apply = editintent.ApplyAll
		}
		var applied bool
		if text, applied = apply(text, repl.Old, repl.New); !applied {
			return before, false
		}
	}
	return text, true
}

func (st *Steerer) Active(id language.ID) (Row, string, bool) {
	if st == nil || st.deps.Env == nil {
		return Row{}, "", false
	}
	if st.deps.Env.PreSearch().ModeFor(id) == hookcfg.ModeOff || !st.deps.Env.HasLanguage(id) {
		return Row{}, "", false
	}
	for _, row := range Table() {
		if row.Lang.ID != string(id) {
			continue
		}
		server, ok := st.wiredServer(row, id)
		return row, server, ok
	}
	return Row{}, "", false
}

func (st *Steerer) Edits(req EditRequest) []EditNotice {
	if st == nil || st.deps.Env == nil {
		return nil
	}
	id := language.ForExtension(filepath.Ext(req.Path)).ID
	row, server, ok := st.Active(id)
	if !ok {
		return nil
	}
	source, found := st.deps.Env.Source(req.CWD, req.Path)
	if !found {
		return nil
	}
	after, changed := req.after(source.Text)
	if !changed {
		return nil
	}
	var notices []EditNotice
	for _, change := range editintent.Detect(source.Rel, source.Text, after) {
		notices = append(notices, EditNotice{Change: change, Row: row, Server: server})
	}
	return notices
}

func (st *Steerer) EditText(notice EditNotice) (string, error) {
	name := "hooks/edit-rename.txt.tmpl"
	if notice.Change.Kind == editintent.Signature {
		name = "hooks/edit-signature.txt.tmpl"
	}
	return st.renderEdit(name, notice)
}

func (st *Steerer) EditRemind(notice EditNotice) (string, error) {
	return st.renderEdit("hooks/edit-remind.txt.tmpl", notice)
}

func (st *Steerer) renderEdit(name string, notice EditNotice) (string, error) {
	return st.deps.Templates.Render(name, editView{
		Label: notice.Row.Label, Old: notice.Change.Old, New: notice.Change.New,
		Rename: "mcp__" + notice.Server + "__" + notice.Row.Rename,
		Refs:   "mcp__" + notice.Server + "__" + notice.Row.Refs,
		Load:   !st.deps.Codex,
	})
}

type editView struct {
	Label, Old, New, Rename, Refs string
	Load                          bool
}
