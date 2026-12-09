package cursor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func RemoveRules(projectDir string) (removed []string, ledger ownedfile.Ledger, err error) {
	return RemoveRulesWhere(projectDir, func(string) bool { return true })
}

func OwnedRules(projectDir string, match func(id string) bool) []string {
	entries, err := os.ReadDir(filepath.Join(projectDir, RulesDir))
	if err != nil {
		return nil
	}
	var ids []string
	for _, entry := range entries {
		id, isRule := strings.CutSuffix(entry.Name(), ".mdc")
		if !isRule || entry.IsDir() || !match(id) {
			continue
		}
		if _, ours, checkErr := ownedfile.Check(
			filepath.Join(projectDir, RulesDir, entry.Name()),
		); checkErr == nil && ours {
			ids = append(ids, id)
		}
	}
	return ids
}

func RemoveRulesWhere(
	projectDir string, drop func(id string) bool,
) (removed []string, ledger ownedfile.Ledger, err error) {
	dir := filepath.Join(projectDir, RulesDir)
	var entries []os.DirEntry
	entries, err = os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ledger, nil
		}
		return nil, ledger, fmt.Errorf("read dir %q: %w", dir, err)
	}

	for _, entry := range entries {
		id, isRule := strings.CutSuffix(entry.Name(), ".mdc")
		if entry.IsDir() || !isRule || !drop(id) {
			continue
		}
		outcome, saved, ruleErr := ownedfile.RemoveOwned(filepath.Join(dir, entry.Name()))
		ledger.BackedUp = append(ledger.BackedUp, saved.BackedUp...)
		if ruleErr != nil {
			return removed, ledger, ruleErr
		}
		if outcome == ownedfile.Removed {
			removed = append(removed, id)
		}
	}

	if err = disk.RemoveEmptyDir(dir); err != nil {
		return removed, ledger, fmt.Errorf("remove empty dir: %w", err)
	}
	return removed, ledger, nil
}
