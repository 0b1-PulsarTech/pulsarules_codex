package loader

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

type fileError struct {
	File string
	Lead string
	Err  error
}

func (fault *fileError) Error() string {
	return fault.Err.Error()
}

func (fault *fileError) Unwrap() error {
	return fault.Err
}

type reworded struct {
	text  string
	cause error
}

func (fault *reworded) Error() string { return fault.text }

func (fault *reworded) Unwrap() error { return fault.cause }

func leadOf(err error, file *projectfile.File) string {
	if located, isLocated := errors.AsType[*fileError](err); isLocated && located.Lead != "" {
		return located.Lead
	}
	if file != nil {
		return file.Path
	}
	return ""
}

func faultFile(err error, file *projectfile.File) string {
	if located, isLocated := errors.AsType[*fileError](err); isLocated {
		return located.File
	}
	if file == nil {
		return projectfile.Name
	}
	if len(file.Sources) > 0 {
		return file.Sources[0]
	}
	return file.Path
}

func privateOnlyParams() map[string][]string {
	// A value naming a person, a customer or a mailbox must never travel in a published file.
	return map[string][]string{
		"history-leak": {
			"private_terms", "detect", "detect_exempt", "require_scanned",
		},
		"root-commit":   {"root_subject"},
		"commit-author": {"expected_email"},
	}
}

func trackedFault(file *projectfile.File) error {
	for _, id := range slices.Sorted(maps.Keys(file.Analyzers)) {
		if key, found := guardedKey(id, file.Analyzers[id]); found {
			return refusal(file.Path, "analyzers."+id+key)
		}
	}
	for at, override := range file.Overrides {
		for _, id := range slices.Sorted(maps.Keys(override.Analyzers)) {
			if _, guarded := privateOnlyParams()[id]; guarded {
				return refusal(file.Path, fmt.Sprintf("overrides[%d].analyzers.%s", at, id))
			}
		}
	}
	if key := file.Gate.PolicyKey(); key != "" {
		return refusal(file.Path, key)
	}
	return nil
}

func userFault(file *projectfile.File) error {
	// These keys describe one project, so a user file would bend every repository it reads.
	keys := []struct {
		name string
		set  bool
	}{
		{"languages", file.Languages != nil},
		{"exclude_languages", file.ExcludeLanguages != nil},
		{"language_depth", file.LanguageDepth != nil},
	}
	for _, key := range keys {
		if key.set {
			return &fileError{File: file.Path, Err: fmt.Errorf(
				"%s: %s is read only from the project or private config, never the user config",
				file.Path, key.name,
			)}
		}
	}
	return nil
}

func guardedKey(id string, entry projectfile.AnalyzerEntry) (string, bool) {
	// The suffix names the first setting a published file may not make for a guarded id.
	keys, guarded := privateOnlyParams()[id]
	if !guarded {
		return "", false
	}
	if entry.Enabled != nil {
		return ".enabled", true
	}
	if entry.Severity != "" {
		return ".severity", true
	}
	for _, key := range keys {
		if _, set := entry.Params[key]; set {
			return ".params." + key, true
		}
	}
	return "", false
}

func refusal(path, where string) error {
	return &fileError{File: path, Err: fmt.Errorf(
		"%s: %s is read only from the user or private config, never a tracked file", path, where,
	)}
}
