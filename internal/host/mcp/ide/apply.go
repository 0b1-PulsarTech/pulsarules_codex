package ide

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Result struct {
	Backup  string
	Removed []string
	Failed  []string
	Skipped []string
}

func (plan Plan) Apply(claude Claude) (Result, error) {
	if len(plan.Candidates) == 0 {
		return Result{}, nil
	}
	var result Result
	var safe []Candidate
	for _, candidate := range plan.Candidates {
		if SafeName(candidate.Name) {
			safe = append(safe, candidate)
			continue
		}
		result.Skipped = append(result.Skipped, candidate.Name)
	}
	if len(safe) == 0 {
		return result, nil
	}
	if !claude.Installed() {
		return Result{}, ErrClaudeMissing
	}
	backup, err := plan.backup()
	if err != nil {
		return Result{}, fmt.Errorf("back up: %w", err)
	}
	result.Backup = backup
	var failures []error
	for _, candidate := range safe {
		if err = claude.RemoveUser(candidate.Name); err != nil {
			result.Failed = append(result.Failed, candidate.Name)
			failures = append(failures, fmt.Errorf("%w: %s: %w", ErrRemove, candidate.Name, err))
			continue
		}
		result.Removed = append(result.Removed, candidate.Name)
	}
	return result, errors.Join(failures...)
}

func (plan Plan) backup() (string, error) {
	// CreateTemp gives a unique name and mode 0600, so a second run never overwrites the first.
	file, err := os.CreateTemp(
		filepath.Dir(plan.Path),
		filepath.Base(plan.Path)+".pulsarules-backup-*",
	)
	if err != nil {
		return "", fmt.Errorf("create: %w", err)
	}
	_, err = file.Write(plan.raw)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(file.Name())
		return "", fmt.Errorf("write %q: %w", file.Name(), err)
	}
	return file.Name(), nil
}
