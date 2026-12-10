package eventlog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const (
	Prefix        = "skill-events-"
	rotatedSuffix = ".old"
)

type Kind string

const (
	KindEdit      Kind = "edit"
	KindFinding   Kind = "finding"
	KindDeny      Kind = "deny"
	KindSkillLoad Kind = "skill-load"
	KindWholeRead Kind = "whole-read"
	KindFailure   Kind = "failure"
	KindLoop      Kind = "loop"
	KindTurn      Kind = "turn"
)

const (
	LoopNote   = "note"
	LoopSilent = "silent"
	LoopTurn   = "turn"
	TurnStart  = "start"
	TurnEnd    = "end"
)

type Event struct {
	Kind     Kind   `json:"kind"`
	Language string `json:"language,omitempty"`
	Lines    int    `json:"lines,omitempty"`
	Rule     string `json:"rule,omitempty"`
	Skill    string `json:"skill,omitempty"`
	Reason   string `json:"reason,omitempty"`
	Key      string `json:"key,omitempty"`
	Tool     string `json:"tool,omitempty"`
	At       int64  `json:"at,omitempty"`
}

type Log struct {
	Dir      string
	MaxBytes int
}

func Key(agent string) string {
	const keyBytes = 8
	if agent == "" {
		return "main"
	}
	sum := sha256.Sum256([]byte(agent))
	return hex.EncodeToString(sum[:keyBytes])
}

func (log Log) Path(session, agent string) string {
	return filepath.Join(log.Dir, Prefix+Key(agent)+"."+session)
}

func (log Log) Append(session, agent string, events ...Event) error {
	if len(events) == 0 {
		return nil
	}
	var body bytes.Buffer
	for _, event := range events {
		line, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("encode hook event: %w", err)
		}
		body.Write(line)
		body.WriteByte('\n')
	}
	path := log.Path(session, agent)
	if stat, err := os.Stat(path); err == nil && stat.Size() >= int64(log.limit()) {
		if err = os.Rename(path, path+rotatedSuffix); err != nil {
			return fmt.Errorf("rotate hook event log: %w", err)
		}
	}
	const flags = os.O_APPEND | os.O_CREATE | os.O_WRONLY
	file, err := os.OpenFile(filepath.Clean(path), flags, 0o600)
	if err != nil {
		return fmt.Errorf("open hook event log: %w", err)
	}
	if _, err = file.Write(body.Bytes()); err != nil {
		_ = file.Close()
		return fmt.Errorf("append hook event: %w", err)
	}
	if err = file.Close(); err != nil {
		return fmt.Errorf("close hook event log: %w", err)
	}
	return nil
}

func (log Log) limit() int {
	const defaultMaxBytes = 64 << 10
	if log.MaxBytes > 0 {
		return log.MaxBytes
	}
	return defaultMaxBytes
}

func (log Log) Read(session, agent string) []Event {
	path := log.Path(session, agent)
	return slices.Concat(readFile(path+rotatedSuffix), readFile(path))
}

func (log Log) Logs(session string) [][]Event {
	paths, err := filepath.Glob(filepath.Join(log.Dir, Prefix+"*"))
	if err != nil {
		return nil
	}
	slices.Sort(paths)
	var logs [][]Event
	for _, path := range paths {
		if strings.HasSuffix(path, rotatedSuffix) || !matchesSession(path, session) {
			continue
		}
		logs = append(logs, slices.Concat(readFile(path+rotatedSuffix), readFile(path)))
	}
	return logs
}

func matchesSession(path, session string) bool {
	if session == "" {
		return true
	}
	_, name, found := strings.Cut(filepath.Base(path), ".")
	return found && name == session
}

func readFile(path string) []Event {
	body, err := disk.ReadOptional(path)
	if err != nil {
		return nil
	}
	var events []Event
	for line := range bytes.Lines(body) {
		var event Event
		if json.Unmarshal(line, &event) == nil && event.Kind != "" {
			events = append(events, event)
		}
	}
	return events
}

func (log Log) Prune(maxAge time.Duration) error {
	paths, err := filepath.Glob(filepath.Join(log.Dir, Prefix+"*"))
	if err != nil {
		return fmt.Errorf("list hook event logs: %w", err)
	}
	var failed []error
	for _, path := range paths {
		stat, statErr := os.Stat(path)
		if statErr != nil || !stat.Mode().IsRegular() || time.Since(stat.ModTime()) < maxAge {
			continue
		}
		if rmErr := os.Remove(path); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			failed = append(failed, fmt.Errorf("prune hook event log: %w", rmErr))
		}
	}
	return errors.Join(failed...)
}
