package hook

import (
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/throwsite"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectroot"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func (disp *Dispatcher) preEditRows() []hookRow {
	const event, mode = "PreToolUse", "pre-edit"
	tools := trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools}
	routed := func(in hookPayload) bool {
		return in.patchOp.PreEdit() && disp.router.Routes(in.ToolInput.FilePath)
	}
	return []hookRow{
		{
			ID: "router-reminder", Event: event, Mode: mode, Tools: tools, Match: routed,
			Requires:  trigger.Requires{SessionLacks: "router-loaded"},
			Frequency: trigger.OncePerTurn, Produce: disp.asset("hooks/router-reminder.txt"),
		},
		{
			// Gate per file path, not per session: the failure this hook guards against
			// recurs at each routed file's first write, so muting after file 1 would leave
			// files 2..N unguarded. A re-edit of the same file stays silent.
			ID: "pre-edit", Event: event, Mode: mode, Tools: tools, Match: routed,
			Group: "pre-edit-file", Frequency: trigger.OncePerFile,
			Key:     func(in hookPayload) string { return in.ToolInput.FilePath },
			Produce: disp.asset("hooks/pre-edit.txt"),
		},
	}
}

const codexEditTools = "^(apply_patch|Edit|Write|MultiEdit)$"

func (disp *Dispatcher) postEditRows() []hookRow {
	const event, mode = "PostToolUse", "post-edit"
	tools := trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools}
	edited := func(in hookPayload) bool { return in.patchOp.PostEdit() }
	routedWith := func(withSkills bool) func(hookPayload) bool {
		return func(in hookPayload) bool {
			path := in.ToolInput.FilePath
			return edited(in) && disp.router.Routes(path) &&
				(len(disp.relevantSkills(path)) > 0) == withSkills
		}
	}
	return []hookRow{
		{
			ID: "post-edit-mark", Event: event, Mode: mode, Tools: tools, Match: edited,
			Action: trigger.Mark, Mark: trigger.Marker{Name: "edited"},
		},
		{
			ID: "post-edit-clean", Event: event, Mode: mode, Tools: tools, Match: edited,
			Produce: func(in hookPayload) (trigger.Emission, error) {
				return trigger.Emission{Text: disp.autoCleanEdited(in.ToolInput.FilePath)}, nil
			},
		},
		{
			// Per file, so editing another file between two edits does not re-announce this one.
			ID: "post-edit-throw", Event: event, Mode: mode, Tools: tools,
			Requires: trigger.Requires{ProjectDir: true}, Frequency: trigger.OncePerContent,
			Key: func(in hookPayload) string { return in.ToolInput.FilePath },
			Match: func(in hookPayload) bool {
				return edited(in) && disp.throws.Handles(filepath.Ext(in.ToolInput.FilePath))
			},
			Produce: disp.throwEmission,
		},
		{
			ID:      "post-edit-generic",
			Event:   event,
			Mode:    mode,
			Tools:   tools,
			Match:   routedWith(false),
			Produce: disp.genericEmission,
		},
		{
			ID:        "post-edit-checklist",
			Event:     event,
			Mode:      mode,
			Tools:     tools,
			Match:     routedWith(true),
			Frequency: trigger.OncePerContent,
			Produce:   disp.checklistEmission,
		},
	}
}

func (disp *Dispatcher) genericEmission(in hookPayload) (trigger.Emission, error) {
	// post-edit.txt names Go commands, which mean nothing for a Dart or TS file.
	asset := "hooks/post-edit-other.txt"
	if isGoFile(in.ToolInput.FilePath) {
		asset = "hooks/post-edit.txt"
	}
	return disp.asset(asset)(in)
}

func (disp *Dispatcher) checklistEmission(in hookPayload) (trigger.Emission, error) {
	filePath := in.ToolInput.FilePath
	text, err := renderPostEditChecklist(disp.templates, postEditChecklist{
		BaseName: printable.Path(filepath.Base(filePath)),
		SkillIDs: disp.relevantSkills(filePath),
		IsGo:     isGoFile(filePath),
	})
	return trigger.Emission{Text: text}, err
}

func preEditFileEvent(filePath string) string { return fileEvent("pre-edit-file-", filePath) }

func fileEvent(prefix, filePath string) string {
	const eventKeyHexChars = 32
	// Half the sha256 sum; plenty to avoid collisions among edited files.
	return prefix + fingerprint([]byte(filePath))[:eventKeyHexChars]
}

type postEditChecklist struct {
	BaseName string
	SkillIDs []string
	IsGo     bool
}

func isGoFile(filePath string) bool {
	return language.ForExtension(filepath.Ext(filePath)).ID == language.Go
}

func renderPostEditChecklist(assets templates.Set, doc postEditChecklist) (string, error) {
	return assets.Render("hooks/post-edit-checklist.txt.tmpl", doc)
}

func (disp *Dispatcher) throwEmission(in hookPayload) (trigger.Emission, error) {
	filePath := in.ToolInput.FilePath
	ext := filepath.Ext(filePath)
	resolved, err := projectroot.ResolveInside(disp.projectDir, filePath)
	if err != nil {
		disp.debugThrowSkip(filePath, err.Error())
		return trigger.Emission{}, nil
	}
	if reason := projectroot.StatGate(resolved); reason != "" {
		disp.debugThrowSkip(filePath, reason)
		return trigger.Emission{}, nil
	}
	src, err := os.ReadFile(resolved) //nolint:gosec // resolved by ResolveInside.
	if err != nil {
		disp.debugThrowSkip(filePath, err.Error())
		return trigger.Emission{}, nil
	}
	hits := disp.throws.Scan(ext, string(src))
	if len(hits) == 0 {
		return trigger.Emission{}, nil
	}
	// A skill that is not installed here must not be named, as in the checklist.
	skill := disp.throws.SkillFor(ext)
	if !disp.facts.SkillInstalled(skill) {
		skill = ""
	}
	return trigger.Emission{
		Text: throwsite.Notice(printable.Path(filepath.Base(filePath)), hits, skill),
	}, nil
}

func (disp *Dispatcher) debugThrowSkip(filePath, reason string) {
	disp.logger.Debug("throw scan skipped", "path", filePath, "reason", reason)
}
