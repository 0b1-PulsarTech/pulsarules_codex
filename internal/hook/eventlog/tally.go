package eventlog

import (
	"maps"
	"slices"
)

type Counts struct {
	Edits    int
	Lines    int
	Findings int
	Rules    map[string]int
}

func Count(events []Event, language string) Counts {
	counts := Counts{Rules: map[string]int{}}
	for _, event := range events {
		if event.Language != language {
			continue
		}
		switch event.Kind {
		case KindEdit:
			counts.Edits++
			counts.Lines += event.Lines
		case KindFinding:
			counts.Findings++
			counts.Rules[event.Rule]++
		}
	}
	return counts
}

func (counts Counts) Repeated() (rule string, times int) {
	const repeats = 2
	for _, name := range slices.Sorted(maps.Keys(counts.Rules)) {
		if count := counts.Rules[name]; count >= repeats && count > times {
			rule, times = name, count
		}
	}
	return rule, times
}

type Edited struct {
	Count int
	Lines int
}

type Summary struct {
	Edits        map[string]Edited
	Findings     map[string]int
	Denies       int
	Loads        int
	DeniedSkills int
	Converted    int
	LoopNotes    int
	LoopSilent   int
	TurnNotes    int
}

func Summarize(logs [][]Event) Summary {
	sum := Summary{Edits: map[string]Edited{}, Findings: map[string]int{}}
	for _, events := range logs {
		sum.add(events)
	}
	return sum
}

func (sum *Summary) add(events []Event) {
	denied := map[string]bool{}
	for _, event := range events {
		switch event.Kind {
		case KindEdit:
			edited := sum.Edits[event.Language]
			sum.Edits[event.Language] = Edited{
				Count: edited.Count + 1,
				Lines: edited.Lines + event.Lines,
			}
		case KindFinding:
			sum.Findings[event.Rule]++
		case KindDeny:
			sum.Denies++
			if _, seen := denied[event.Skill]; !seen {
				denied[event.Skill] = false
				sum.DeniedSkills++
			}
		case KindLoop:
			sum.countLoop(event)
		case KindSkillLoad:
			sum.Loads++
			if converted, seen := denied[event.Skill]; seen && !converted {
				denied[event.Skill] = true
				sum.Converted++
			}
		}
	}
}

func (sum *Summary) countLoop(event Event) {
	switch event.Reason {
	case LoopNote:
		sum.LoopNotes++
	case LoopSilent:
		sum.LoopSilent++
	case LoopTurn:
		sum.TurnNotes++
	}
}
