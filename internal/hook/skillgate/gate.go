package skillgate

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Edit struct {
	Old string
	New string
}

type Call struct {
	Session    string
	AgentID    string
	AgentType  string
	Tool       string
	ProjectDir string
	CWD        string
	FilePath   string
	Command    string
	Content    string
	Skill      string
	Edits      []Edit
	// PerCall marks a host with no Skill tool hook, so nothing could ever release a deny.
	PerCall bool
}

type Cause string

const (
	CausePath       Cause = "path"
	CauseCommand    Cause = "command"
	CauseEscalation Cause = "escalation"
)

type Need struct {
	Skill    string
	Reason   string
	Mode     hookcfg.Mode
	Cause    Cause
	Language string
}

type Gate struct {
	Index     *knowledge.Index
	Installed func(id string) bool
	Config    hookcfg.SkillGate
	Store     Store
	Agents    Agents
	Spawn     func(job asynccheck.Job) error
}

func (gate Gate) Needed(call Call) (Need, bool) {
	if gate.Index == nil || call.PerCall ||
		!gate.Agents.HasSkillTool(call.AgentID, call.AgentType) {
		return Need{}, false
	}
	state := gate.refresh(call)
	for _, skill := range gate.Agents.Preloaded(call.AgentID, call.AgentType) {
		state.Loaded = append(state.Loaded, bareSkill(skill))
	}
	for _, need := range gate.candidates(call, state) {
		if slices.Contains(state.Loaded, need.Skill) || !gate.Installed(need.Skill) {
			continue
		}
		need.Mode = gate.Config.ModeFor(need.Skill)
		if need.Mode != hookcfg.ModeOff {
			return need, true
		}
	}
	return Need{}, false
}

func (gate Gate) candidates(call Call, state State) []Need {
	const gateLabel = "pulsarules skill gate: "
	var needs []Need
	paths := writtenPaths(call)
	for _, skill := range gate.Index.SkillsOrdered() {
		for _, words := range skill.LoadBefore.CommandWords() {
			if call.Tool == "Bash" && Runs(call.Command, words) {
				needs = append(
					needs,
					Need{Skill: skill.ID, Cause: CauseCommand, Reason: fmt.Sprintf(
						"%sload the %s skill with the Skill tool before running `%s`; "+
							"the command goes through once it is loaded.",
						gateLabel, skill.ID, strings.Join(words, " "))},
				)
			}
		}
		for _, rel := range paths {
			if skill.LoadBefore.MatchesPath(rel) {
				needs = append(needs, Need{
					Skill: skill.ID, Cause: CausePath, Language: languageOf(rel),
					Reason: fmt.Sprintf(
						"%sload the %s skill with the Skill tool before writing %s; this "+
							"project binds that path to it, and the write goes through once "+
							"it is loaded.", gateLabel, skill.ID, rel),
				})
			}
		}
	}
	return append(needs, heldNeeds(state, paths)...)
}

func bareSkill(skill string) string {
	// A plugin skill arrives as plugin:skill; the gate names the bare skill.
	if _, bare, found := strings.CutLast(skill, ":"); found {
		return bare
	}
	return skill
}

func (gate Gate) Loaded(call Call, skill string) error {
	skill = bareSkill(skill)
	state := gate.Store.Load(call.Session, call.AgentID)
	if !slices.Contains(state.Loaded, skill) {
		state.Loaded = append(state.Loaded, skill)
	}
	for lang, held := range state.Pending {
		if held.Skill == skill {
			delete(state.Pending, lang)
		}
	}
	err := gate.events().Append(call.Session, call.AgentID,
		eventlog.Event{Kind: eventlog.KindSkillLoad, Skill: skill})
	return errors.Join(err, gate.Store.Save(call.Session, call.AgentID, state))
}

func (gate Gate) Warned(call Call, skill string) (bool, error) {
	state := gate.Store.Load(call.Session, call.AgentID)
	if slices.Contains(state.Warned, skill) {
		return false, nil
	}
	state.Warned = append(state.Warned, skill)
	return true, gate.Store.Save(call.Session, call.AgentID, state)
}

func writtenPaths(call Call) []string {
	base := cmp.Or(call.CWD, call.ProjectDir)
	targets := []string{call.FilePath}
	if call.Tool == "Bash" {
		targets = Targets(call.Command, base)
	}
	var paths []string
	for _, target := range targets {
		if target == "" || call.ProjectDir == "" {
			continue
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(base, target)
		}
		rel, err := filepath.Rel(call.ProjectDir, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		paths = append(paths, filepath.ToSlash(rel))
	}
	return paths
}

func languageOf(rel string) string {
	return string(language.ForExtension(filepath.Ext(rel)).ID)
}
