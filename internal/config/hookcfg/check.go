package hookcfg

import (
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func (entry Entry) Check(root *strictyaml.Field, problems *strictyaml.Problems) {
	entry.checkPreSearch(root, problems)
	hooks := root.Key("hooks")
	entry.Steering.check(hooks.Key("steering"), problems)
	entry.TrackerSync.check(hooks.Key("tracker-sync"), problems)
	entry.SkillRank.check(hooks.Key("skill-rank"), problems)
	entry.SkillGate.check(hooks.Key("skill-gate"), problems)
	entry.WholeRead.check(hooks.Key("whole-read"), problems)
	entry.LoopGuard.check(hooks.Key("loop-guard"), problems)
	entry.Guards.check(hooks.Key("guards"), problems)
	checkChoice(problems, hooks.Key("subagent-stop").Key("mode"), "mode",
		entry.SubagentStop.Mode, SubagentStopModes())
	checkChoice(problems, hooks.Key("post-edit-analysis").Key("mode"), "mode",
		entry.PostEdit.Mode, SyncModes())
}

func (sync TrackerSync) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const maxMinutes = 24 * 60
	checkChoice(problems, field.Key("mode"), "mode", sync.Mode, SyncModes())
	if minutes := sync.IntervalMinutes; minutes != nil && (*minutes < 1 || *minutes > maxMinutes) {
		problems.Report(field.Key("interval_minutes"), "%d is out of range (want 1..%d)",
			*minutes, maxMinutes)
	}
	if sync.Project != "" && !ValidProject(sync.Project) {
		problems.Report(field.Key("project"), "%q is not a valid project key",
			strictyaml.ClipValue(sync.Project))
	}
}

func (entry Entry) checkPreSearch(root *strictyaml.Field, problems *strictyaml.Problems) {
	search := root.Key("hooks").Key("pre-search")
	pre := entry.PreSearch
	checkChoice(problems, search.Key("mode"), "mode", pre.Mode, Modes())
	checkChoice(problems, search.Key("frequency"), "frequency", pre.Frequency, Frequencies())
	steered := Steered()
	for _, lang := range slices.Sorted(maps.Keys(pre.Languages)) {
		field := search.Key("languages").Key(string(lang))
		if !slices.Contains(steered, lang) {
			problems.Report(field, "%q has no pre-search steering (want %s)",
				strictyaml.ClipValue(string(lang)), joinNames(steered))
			continue
		}
		checkChoice(problems, field.Key("mode"), "mode", pre.Languages[lang].Mode, Modes())
	}
}

func checkChoice[Value ~string](
	problems *strictyaml.Problems, field *strictyaml.Field, noun string, value Value, want []Value,
) {
	if value == "" || slices.Contains(want, value) {
		return
	}
	problems.Report(field, "unknown %s %q (want %s)",
		noun, strictyaml.ClipValue(string(value)), joinNames(want))
}

func joinNames[Value ~string](values []Value) string {
	names := make([]string, 0, len(values))
	for _, value := range values {
		names = append(names, string(value))
	}
	return strings.Join(names, "|")
}
