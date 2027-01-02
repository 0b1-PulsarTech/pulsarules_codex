package agents

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

type Profile string

const (
	ProfileFull    Profile = "full"
	ProfileProject Profile = "project"
)

func profileOf(content []byte) Profile {
	_, after, isMarked := bytes.Cut(content, []byte(ownedfile.Marker))
	header, _, _ := bytes.Cut(after, []byte("\n"))
	if isMarked && bytes.Contains(header, []byte("; profile="+string(ProfileProject)+";")) {
		return ProfileProject
	}
	return ProfileFull
}

func IsProjectOnly(dir string) bool {
	content, err := os.ReadFile(filepath.Join(dir, FileName)) //nolint:gosec // the project's file.
	return err == nil && profileOf(content) == ProfileProject
}

func holdsFullPage(path string) bool {
	// An unreadable file reads as absent here; the write that follows reports why.
	content, err := os.ReadFile(path) //nolint:gosec // the project's file.
	if err != nil {
		return false
	}
	// Judged with the section emptied, so what the user writes there claims no profile.
	region := keeping(ScopeProject).Region
	if _, isFound, _ := region.Inside(content); isFound {
		if content, err = region.Replace(content, nil); err != nil {
			return false
		}
	}
	return bytes.Contains(content, []byte(ownedfile.Marker)) && profileOf(content) == ProfileFull
}
