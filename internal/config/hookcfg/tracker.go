package hookcfg

import (
	"cmp"
	"strings"
	"time"
)

const ModeOn Mode = "on"

type TrackerSync struct {
	Mode            Mode   `yaml:"mode"`
	IntervalMinutes *int   `yaml:"interval_minutes"`
	Project         string `yaml:"project"`
}

func SyncModes() []Mode {
	return []Mode{ModeOn, ModeOff}
}

func (sync TrackerSync) Enabled() bool {
	return sync.Mode != ModeOff
}

func (sync TrackerSync) Interval() time.Duration {
	const defaultMinutes = 30
	if sync.IntervalMinutes == nil {
		return defaultMinutes * time.Minute
	}
	return time.Duration(*sync.IntervalMinutes) * time.Minute
}

func (sync TrackerSync) overlaid(over TrackerSync) TrackerSync {
	return TrackerSync{
		Mode:            cmp.Or(over.Mode, sync.Mode),
		IntervalMinutes: cmp.Or(over.IntervalMinutes, sync.IntervalMinutes),
		Project:         cmp.Or(over.Project, sync.Project),
	}
}

func ValidProject(key string) bool {
	const maxLen = 64
	if key == "" || len(key) > maxLen {
		return false
	}
	for idx := range len(key) {
		char := key[idx]
		letter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
		if !letter && (char < '0' || char > '9') && !strings.ContainsRune("-_.", rune(char)) {
			return false
		}
	}
	return true
}
