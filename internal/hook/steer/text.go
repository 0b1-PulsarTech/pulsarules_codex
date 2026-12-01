package steer

import "strings"

type view struct {
	Label   string
	Command string
	Server  string
	Select  string
	Note    string
	Tools   []Tool
	Load    bool
}

func (st *Steerer) Deny(dec Decision) (string, error) {
	return st.render("hooks/pre-search-deny.txt.tmpl", dec)
}

func (st *Steerer) Nudge(dec Decision) (string, error) {
	return st.render("hooks/pre-search.txt.tmpl", dec)
}

func (st *Steerer) render(name string, dec Decision) (string, error) {
	return st.deps.Templates.Render(name, view{
		Label:   dec.Row.Label,
		Command: dec.Row.Command,
		Server:  dec.Server,
		Select: strings.Join(
			dec.Row.QualifiedTools(dec.Server),
			",",
		),
		Note:  dec.Row.Note,
		Tools: dec.Row.Tools,
		// Codex has no deferred tool loader, so only Claude is told to load the tools first.
		Load: !st.deps.Codex,
	})
}
