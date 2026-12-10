package readnote

import (
	"os/exec"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Spec[Input trigger.Payload] struct {
	Settings hookcfg.WholeRead
	Texts    templates.Set
	IsCodex  bool
	// Server is the name the gopls MCP is wired under; empty when none is wired.
	Server string
	// HasCLI reports whether the gopls command is on PATH; nil looks it up.
	HasCLI  func() bool
	Log     eventlog.Log
	Request func(Input) Request
	Session func(Input) string
}

type Hit struct {
	Path  string
	Tool  string
	Lines int
	Lang  string
}

type view struct {
	Path     string
	Quoted   string
	Server   string
	Lines    int
	Deny     bool
	Go       bool
	Worktree bool
	CLI      bool
	Claude   bool
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	mode := spec.Settings.ModeOrDefault()
	action, frequency := trigger.Deny, trigger.EveryCall
	if mode == hookcfg.ModeNudge {
		action, frequency = trigger.Context, trigger.OncePerFile
	}
	find := spec.finder()
	return []trigger.Row[Input]{{
		ID: "whole-read", Event: "PreToolUse", Mode: "pre-search",
		Tools:     trigger.Tools{Claude: "Read|Bash", Codex: "Bash"},
		Frequency: frequency, Action: action,
		Match: func(in Input) bool {
			if mode == hookcfg.ModeOff {
				return false
			}
			_, hit := find(in)
			return hit
		},
		Key: func(in Input) string {
			found, _ := find(in)
			return trigger.AgentKey(in.Agent()) + "-" + found.Path
		},
		Produce: func(in Input) (trigger.Emission, error) {
			hit, found := find(in)
			if !found {
				return trigger.Emission{}, nil
			}
			return spec.produce(in, hit, action == trigger.Deny)
		},
	}}
}

func (spec Spec[Input]) finder() func(Input) (Hit, bool) {
	var (
		lock sync.Mutex
		memo struct {
			req   Request
			hit   Hit
			found bool
			has   bool
		}
	)
	return func(in Input) (Hit, bool) {
		req := spec.Request(in)
		lock.Lock()
		defer lock.Unlock()
		if !memo.has || memo.req != req {
			memo.hit, memo.found = spec.find(req)
			memo.req, memo.has = req, true
		}
		return memo.hit, memo.found
	}
}

func (spec Spec[Input]) find(req Request) (Hit, bool) {
	limit := spec.Settings.Threshold()
	for _, read := range req.Reads() {
		if read.Count > 0 && read.Count <= limit {
			continue
		}
		total, lang, ok := sourceLines(read.Path, limit)
		if ok && read.Span(total) > limit {
			return Hit{Path: read.Path, Tool: req.Tool, Lines: total, Lang: lang}, true
		}
	}
	return Hit{}, false
}

func (spec Spec[Input]) produce(in Input, hit Hit, isDeny bool) (trigger.Emission, error) {
	isWorktree := inLinkedWorktree(hit.Path)
	text, err := spec.Texts.Render("hooks/whole-read.txt.tmpl", view{
		Path: hit.Path, Quoted: shellQuote(hit.Path), Server: spec.Server, Lines: hit.Lines,
		Deny: isDeny, Go: hit.Lang == "go", Worktree: isWorktree,
		CLI: isWorktree && spec.hasCLI(), Claude: !spec.IsCodex,
	})
	if err != nil {
		return trigger.Emission{}, err
	}
	reason := "nudge"
	if isDeny {
		reason = "deny"
	}
	// A log failure must not change what the agent is told.
	_ = spec.Log.Append(spec.Session(in), in.Agent(), eventlog.Event{
		Kind: eventlog.KindWholeRead, Language: hit.Lang, Lines: hit.Lines, Reason: reason,
		Tool: hit.Tool, Key: eventlog.Key(hit.Path),
	})
	return trigger.Emission{Text: text}, nil
}

func (spec Spec[Input]) hasCLI() bool {
	if spec.HasCLI != nil {
		return spec.HasCLI()
	}
	_, err := exec.LookPath("gopls")
	return err == nil
}
