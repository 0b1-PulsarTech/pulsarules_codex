package eventlog

import (
	"crypto/sha256"
	"encoding/hex"
)

func (finding Finding) key(file string) string {
	const keyBytes = 8
	sum := sha256.Sum256([]byte(file + "\x00" + finding.Rule + "\x00" + finding.Detail))
	return hex.EncodeToString(sum[:keyBytes])
}

func NewFindings(history []Event, found Report) []Event {
	seen := map[string]bool{}
	for _, event := range history {
		if event.Kind == KindFinding && event.Key != "" {
			seen[event.Key] = true
		}
	}
	var events []Event
	for _, finding := range ParseFindings(found.Text) {
		key := finding.key(found.File)
		if seen[key] {
			continue
		}
		seen[key] = true
		events = append(events, Event{
			Kind: KindFinding, Language: found.Language, Rule: finding.Rule,
			Skill: found.Skill, Key: key,
		})
	}
	return events
}

type Report struct {
	File     string
	Language string
	Skill    string
	Text     string
}
