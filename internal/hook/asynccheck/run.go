package asynccheck

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

const (
	Mode   = "async-check"
	EnvJob = "PULSARULES_ASYNC_JOB"
)

type Job struct {
	Session    string   `json:"session"`
	Agent      string   `json:"agent,omitempty"`
	Language   string   `json:"language"`
	Skill      string   `json:"skill,omitempty"`
	ProjectDir string   `json:"project_dir"`
	Files      []string `json:"files"`
}

func (job Job) Encode() ([]byte, error) {
	body, err := json.Marshal(job)
	if err != nil {
		return nil, fmt.Errorf("encode async check job: %w", err)
	}
	return body, nil
}

func Decode(text string) (Job, error) {
	var job Job
	if err := json.Unmarshal([]byte(text), &job); err != nil {
		return Job{}, fmt.Errorf("decode async check job: %w", err)
	}
	return job, nil
}

type Runner struct {
	Log     eventlog.Log
	Review  func(dir, file string) review.Findings
	Timeout time.Duration
}

func (runner Runner) Run(job Job) error {
	deadline := time.Now().Add(runner.Timeout)
	history := runner.Log.Read(job.Session, job.Agent)
	var events []eventlog.Event
	for _, file := range job.Files {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		found, finished := review.Within(remaining, func() review.Findings {
			return runner.Review(job.ProjectDir, absolute(job.ProjectDir, file))
		})
		if !finished {
			break
		}
		events = append(events, eventlog.NewFindings(
			slices.Concat(history, events),
			eventlog.Report{File: file, Language: job.Language, Skill: job.Skill, Text: found.Text},
		)...)
	}
	return runner.Log.Append(job.Session, job.Agent, events...)
}

func absolute(projectDir, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(projectDir, file)
}
