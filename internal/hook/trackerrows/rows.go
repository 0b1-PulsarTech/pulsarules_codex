package trackerrows

import (
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

const askTool = "AskUserQuestion"

type Spec[Input trigger.Payload] struct {
	Server    string
	Sync      hookcfg.TrackerSync
	Dir       string
	CommonDir func(dir string) (string, error)
	Prompt    func(Input) string
	Tool      func(Input) string
	Held      func(Input) bool
	Texts     templates.Set
}

type syncView struct {
	Project string
	Message bool
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	requires := trigger.Requires{MCPName: spec.Server}
	return append(spec.syncRows(requires), []trigger.Row[Input]{
		{
			ID: "tracker-ask", Event: "PreToolUse", Mode: "pre-ask",
			Tools: trigger.Tools{Claude: askTool}, Requires: requires,
			Frequency: trigger.OncePerSession, Produce: spec.asset("hooks/tracker-ask.txt"),
			Match: func(in Input) bool { return spec.Tool(in) == askTool },
		},
		{
			ID: "tracker-stop", Event: "Stop", Mode: "stop",
			Requires: trigger.Requires{
				NotDialect: dialect.Codex, MCPName: spec.Server,
				TurnHas: "edited", TurnLacks: "tracker-updated",
			},
			Frequency: trigger.OncePerTurn, Produce: spec.asset("hooks/tracker-stop.txt"),
			Match: func(in Input) bool { return !spec.Held(in) },
		},
	}...)
}

func (spec Spec[Input]) syncRows(requires trigger.Requires) []trigger.Row[Input] {
	// The start row shares the group: the briefing session-start asks for is the first sync.
	const group = "tracker-sync"
	tagged := func(in Input) bool {
		const messageTag = "<cross-session-message"
		for line := range strings.Lines(spec.Prompt(in)) {
			if strings.HasPrefix(strings.TrimSpace(line), messageTag) {
				return true
			}
		}
		return false
	}
	enabled := spec.Sync.Enabled()
	return []trigger.Row[Input]{
		{
			ID: "tracker-sync-message", Event: "UserPromptSubmit", Mode: "user-prompt",
			Requires: requires, Produce: spec.syncText(syncView{Message: true}),
			Match: func(in Input) bool { return enabled && tagged(in) },
		},
		{
			ID: "tracker-sync", Event: "UserPromptSubmit", Mode: "user-prompt", Group: group,
			Requires: requires, Frequency: trigger.OncePerWindow, Window: spec.Sync.Interval(),
			Produce: spec.syncText(syncView{}),
			Match:   func(in Input) bool { return enabled && !tagged(in) },
		},
		{
			ID: "tracker-sync-start", Event: "SessionStart", Mode: "session-start", Group: group,
			Requires: requires, Frequency: trigger.OncePerWindow, Window: spec.Sync.Interval(),
			Action: trigger.Mark, Mark: trigger.Marker{Name: "tracker-synced"},
			Match: func(Input) bool { return enabled },
		},
	}
}

func (spec Spec[Input]) asset(name string) func(Input) (trigger.Emission, error) {
	return func(Input) (trigger.Emission, error) {
		text, err := spec.Texts.Text(name)
		return trigger.Emission{Text: text}, err
	}
}

func (spec Spec[Input]) syncText(view syncView) func(Input) (trigger.Emission, error) {
	return func(Input) (trigger.Emission, error) {
		view.Project = spec.project()
		text, err := spec.Texts.Render("hooks/tracker-sync.txt.tmpl", view)
		return trigger.Emission{Text: text}, err
	}
}

func (spec Spec[Input]) project() string {
	if spec.Sync.Project != "" {
		return spec.Sync.Project
	}
	if spec.Dir == "" {
		return ""
	}
	name := filepath.Base(spec.Dir)
	if spec.CommonDir != nil {
		// A linked worktree is named after its directory, so the key comes from the main repository.
		if gitDir, err := spec.CommonDir(spec.Dir); err == nil && filepath.Base(gitDir) == ".git" {
			name = filepath.Base(filepath.Dir(gitDir))
		}
	}
	if !hookcfg.ValidProject(name) {
		return ""
	}
	return name
}
