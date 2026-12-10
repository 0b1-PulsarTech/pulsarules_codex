package steer

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

type view struct {
	Label   string
	Command string
	Server  string
	Select  string
	Note    string
	Tools   []Tool
	Load    bool
	Calls   int
	Repeat  string
	Minutes int
	First   string
	Call    string
	Others  []Tool
	CLI     cliCommands
	Dir     string
	DirArg  string
	Blind   string
}

func (st *Steerer) Deny(dec Decision, repeats int) (string, error) {
	return st.render("hooks/pre-search-deny.txt.tmpl", dec, repeats)
}

func (st *Steerer) Remind(dec Decision) (string, error) {
	return st.render("hooks/pre-search-remind.txt.tmpl", dec, 0)
}

func (st *Steerer) Nudge(dec Decision) (string, error) {
	return st.render("hooks/pre-search.txt.tmpl", dec, 0)
}

func shellQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

func repeatText(repeats int) string {
	if repeats <= 1 {
		return "once more"
	}
	return fmt.Sprintf("%d more times", repeats)
}

func (st *Steerer) render(name string, dec Decision, repeats int) (string, error) {
	var steering hookcfg.Steering
	if st.deps.Env != nil {
		steering = st.deps.Env.Steering()
	}
	first, others := "", []Tool(nil)
	if len(dec.Row.Tools) > 0 {
		first, others = "mcp__"+dec.Server+"__"+dec.Row.Tools[0].Name, dec.Row.Tools[1:]
	}
	cli, _ := cliFor(dec.Row, dec.Symbol)
	return st.deps.Templates.Render(name, view{
		CLI:     cli,
		Dir:     dec.Worktree,
		DirArg:  shellQuote(dec.Worktree),
		Blind:   dec.Blind,
		First:   first,
		Call:    fmt.Sprintf(dec.Row.Call, dec.Row.example(dec.Symbol)),
		Others:  others,
		Label:   dec.Row.Label,
		Command: dec.Row.Command,
		Server:  dec.Server,
		Select: strings.Join(
			dec.Row.SelectTools(dec.Server),
			",",
		),
		Note:  dec.Row.Note,
		Tools: dec.Row.Tools,
		// Codex has no deferred tool loader, so only Claude is told to load the tools first.
		Load:    !st.deps.Codex,
		Calls:   steering.Calls(),
		Repeat:  repeatText(repeats),
		Minutes: int(steering.Span().Minutes()),
	})
}
