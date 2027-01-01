package hook

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/skillgate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func (disp *Dispatcher) preEditRows() []hookRow {
	const event, mode = "PreToolUse", "pre-edit"
	tools := trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools}
	routed := func(in hookPayload) bool {
		return in.patchOp.PreEdit() && disp.router.Routes(in.ToolInput.FilePath)
	}
	return disp.digestSpec().PreEditRows(hookRow{
		// Gate per file path, not per session: the failure this hook guards against
		// recurs at each routed file's first write, so muting after file 1 would leave
		// files 2..N unguarded. A re-edit of the same file stays silent.
		ID: "pre-edit", Event: event, Mode: mode, Tools: tools, Match: routed,
		Group: "pre-edit-file", Frequency: trigger.OncePerFile,
		Key:     func(in hookPayload) string { return in.ToolInput.FilePath },
		Produce: disp.asset("hooks/pre-edit.txt"),
	})
}

func (disp *Dispatcher) isReadOnlyAgent(in hookPayload) bool {
	return disp.skillGate().Agents.IsReadOnly(in.AgentID, in.AgentType)
}

func (disp *Dispatcher) pinsModel(agentType string) bool {
	return disp.skillGate().Agents.PinsModel(agentType)
}

func (disp *Dispatcher) skillGate() skillgate.Gate {
	home, _ := os.UserHomeDir()
	gate := skillgate.Gate{
		Index: disp.index, Installed: func(string) bool { return false },
		Store:  skillgate.Store{Dir: os.TempDir()},
		Agents: skillgate.Agents{ProjectDir: disp.projectDir, Home: home},
		Spawn:  disp.spawnCheck,
	}
	// Events() builds the rows from an empty Dispatcher, which has no facts.
	if disp.facts != nil {
		gate.Installed, gate.Config = disp.facts.SkillInstalled, disp.facts.Hooks().SkillGate
	}
	return gate
}

func (disp *Dispatcher) gateRows() []hookRow {
	return skillgate.Rows(skillgate.Spec[hookPayload]{
		Gate: disp.skillGate(), Call: disp.gateCall, Off: disp.gateOff(),
	})
}

func (disp *Dispatcher) gateOff() bool {
	// Only Claude Code has a Skill tool whose call can release a deny.
	return disp.dialect != "" && disp.dialect != dialect.Claude
}

func (disp *Dispatcher) gateCall(in hookPayload) skillgate.Call {
	input := in.ToolInput
	edits := make([]skillgate.Edit, 0, 1+len(input.Edits))
	edits = append(edits, skillgate.Edit{Old: input.OldString, New: input.NewString})
	for _, edit := range input.Edits {
		edits = append(edits, skillgate.Edit{Old: edit.OldString, New: edit.NewString})
	}
	return skillgate.Call{
		Session: newSessionTracker(in.SessionID).SessionID(), AgentID: in.AgentID,
		AgentType: in.AgentType, Tool: in.ToolName, ProjectDir: disp.projectDir, CWD: in.CWD,
		FilePath: input.FilePath, Command: input.Command, Content: input.Content,
		Skill: input.Skill, Edits: edits, PerCall: in.PerCall,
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
			ID: "post-edit-generic", Event: event, Mode: mode, Tools: tools,
			Match: routedWith(false), Frequency: trigger.OncePerContent,
			Key:     func(in hookPayload) string { return filepath.Ext(in.ToolInput.FilePath) },
			Produce: disp.genericEmission,
		},
		{
			ID:        "post-edit-checklist",
			Event:     event,
			Mode:      mode,
			Tools:     tools,
			Match:     routedWith(true),
			Frequency: trigger.OncePerContent,
			Key:       func(in hookPayload) string { return disp.checklistKey(in.ToolInput.FilePath) },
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
	return trigger.Emission{Text: text, Key: disp.checklistKey(filePath)}, err
}

func (disp *Dispatcher) checklistKey(filePath string) string {
	// The text names the file, but what it asks for changes only with the skills.
	return filepath.Ext(filePath) + " " + strings.Join(disp.relevantSkills(filePath), ",")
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
