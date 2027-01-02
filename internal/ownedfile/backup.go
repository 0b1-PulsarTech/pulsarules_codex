package ownedfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const BackupSuffix = ".pulsarules-backup"

func Backup(path string) (backupPath string, err error) {
	backupPath, err = nextBackupSlot(path)
	if err != nil {
		return "", err
	}
	if err = os.Rename(path, backupPath); err != nil {
		return "", fmt.Errorf("backup %q: %w", path, err)
	}
	return backupPath, nil
}

func nextBackupSlot(path string) (string, error) {
	candidate := path + BackupSuffix
	for attempt := 1; ; attempt++ {
		_, statErr := os.Lstat(candidate)
		if errors.Is(statErr, fs.ErrNotExist) {
			return candidate, nil
		}
		if statErr != nil {
			return "", fmt.Errorf("stat %q: %w", candidate, statErr)
		}
		candidate = fmt.Sprintf("%s.%d", path+BackupSuffix, attempt)
	}
}

func (keep Keeping) copyAside(path string, held heldFile, ledger *Ledger, next string) error {
	backupPath, err := CopyAside(path, held.content, held.mode)
	if err != nil {
		return err
	}
	if keep.Region == (Region{}) {
		ledger.AddBackup(EditedMessage(path, backupPath))
		return nil
	}
	ledger.AddBackup("your text outside the project section left " + path +
		"; a copy is in " + backupPath + "; " + next)
	return nil
}

func CopyAside(path string, content []byte, mode fs.FileMode) (backupPath string, err error) {
	// A copy, so the file itself stays in place until its replacement is complete.
	if backupPath, err = nextBackupSlot(path); err != nil {
		return "", err
	}
	if err = disk.WriteFileAtomic(backupPath, content, mode); err != nil {
		return "", fmt.Errorf("backup %q: %w", path, err)
	}
	return backupPath, nil
}

func Restore(path string) (restored bool, err error) {
	// Restores only the base slot, leaving numbered overflow slots for the user.
	backupPath := path + BackupSuffix
	if _, statErr := os.Lstat(backupPath); statErr != nil {
		if errors.Is(statErr, fs.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("stat %q: %w", backupPath, statErr)
	}
	if err = os.Rename(backupPath, path); err != nil {
		return false, fmt.Errorf("restore %q: %w", backupPath, err)
	}
	return true, nil
}

func BackupMessage(original, backup string) string {
	return fmt.Sprintf("backed up existing %s to %s", original, backup)
}

func RestoreMessage(path string) string {
	return fmt.Sprintf("restored backup to %s", path)
}

func Orphans(path string) ([]string, error) {
	dir := filepath.Dir(path)
	// Scanned rather than probed slot by slot, so a slot past a numbering gap is found.
	entries, err := os.ReadDir(dir)
	if err != nil {
		// A missing dir is a legitimate never-installed target with no
		// orphans to report, and erroring here would break idempotent uninstall.
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan %q: %w", dir, err)
	}
	prefix := filepath.Base(path) + BackupSuffix + "."
	var serials []int
	for _, entry := range entries {
		remainder, found := strings.CutPrefix(entry.Name(), prefix)
		if !found {
			continue
		}
		// The round-trip check rejects a remainder Atoi tolerates but Backup
		// never writes ("007", "+1"), keeping the rebuilt path faithful.
		serial, atoiErr := strconv.Atoi(remainder)
		if atoiErr != nil || strconv.Itoa(serial) != remainder {
			continue
		}
		serials = append(serials, serial)
	}
	slices.Sort(serials)
	var slots []string
	// A base slot holding a copy of ours is never restored, so it stays behind too.
	if _, ours, checkErr := Check(path + BackupSuffix); checkErr != nil {
		return nil, checkErr
	} else if ours {
		slots = append(slots, path+BackupSuffix)
	}
	for _, serial := range serials {
		slots = append(slots, fmt.Sprintf("%s.%d", path+BackupSuffix, serial))
	}
	return slots, nil
}

func OrphanNotes(paths ...string) (notes []string, err error) {
	for _, path := range paths {
		slots, slotsErr := Orphans(path)
		if slotsErr != nil {
			return notes, fmt.Errorf("list backups of %q: %w", path, slotsErr)
		}
		if len(slots) > 0 {
			notes = append(notes, OrphanMessage(path, slots))
		}
	}
	return notes, nil
}

func OrphanMessage(path string, slots []string) string {
	return fmt.Sprintf(
		"left %d earlier backup(s) of %s in place: %s",
		len(slots), path, strings.Join(slots, ", "),
	)
}
