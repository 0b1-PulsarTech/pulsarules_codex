package report

import (
	"encoding/json"
	"fmt"
)

type jsonStep struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Source     string `json:"source"`
	Dir        string `json:"dir"`
	Status     Status `json:"status"`
	Exit       int    `json:"exit"`
	Reruns     int    `json:"reruns"`
	DurationMS int64  `json:"duration_ms"`
	Summary    string `json:"summary"`
	Log        string `json:"log,omitempty"`
}

type jsonReport struct {
	Version   int        `json:"version"`
	Project   string     `json:"project"`
	Branch    string     `json:"branch"`
	Target    string     `json:"target"`
	Range     string     `json:"range"`
	Base      string     `json:"base"`
	Head      string     `json:"head"`
	MemoryCap string     `json:"memory_cap"`
	Scope     string     `json:"scope,omitempty"`
	Deferred  string     `json:"deferred_linters,omitempty"`
	Steps     []jsonStep `json:"steps"`
	Verdict   string     `json:"verdict"`
}

func (rep Report) JSON() ([]byte, error) {
	const schemaVersion = 1
	steps := make([]jsonStep, 0, len(rep.Steps))
	for _, step := range rep.Steps {
		steps = append(steps, jsonStep{
			ID: step.ID, Kind: step.Kind, Source: step.Source, Dir: step.Dir,
			Status: step.Status, Exit: step.Exit, Reruns: step.Reruns,
			DurationMS: step.Duration.Milliseconds(), Summary: Redact(step.Summary),
			Log: step.Log,
		})
	}
	out, err := json.MarshalIndent(jsonReport{
		Version: schemaVersion, Project: rep.Project, Branch: rep.Branch,
		Target: rep.Target, Range: rep.Range, Base: rep.Base, Head: rep.Head,
		MemoryCap: rep.MemoryCap, Scope: rep.Scope, Deferred: rep.Deferred,
		Steps: steps, Verdict: rep.Verdict(),
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode gate report: %w", err)
	}
	return append(out, '\n'), nil
}
