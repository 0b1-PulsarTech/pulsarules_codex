package docs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const gitignoreName = ".gitignore"

func writeFile(filePath, content string) error {
	if err := os.MkdirAll(filepath.Dir(filePath), disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	if err := os.WriteFile(filePath, []byte(content), disk.ModeFilePrivate); err != nil {
		return fmt.Errorf("write %q: %w", filePath, err)
	}
	return nil
}

func backupIfPresent(filePath string) (backedUp string, err error) {
	if _, statErr := os.Lstat(filePath); statErr != nil {
		if errors.Is(statErr, fs.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("stat %q: %w", filePath, statErr)
	}
	backupPath, backupErr := ownedfile.Backup(filePath)
	if backupErr != nil {
		return "", fmt.Errorf("replace existing file: %w", backupErr)
	}
	return ownedfile.BackupMessage(filePath, backupPath), nil
}

func Write(
	dir, docName, body string, ignore gitignore.Mode,
) (backedUp []string, err error) {
	docPath := filepath.Join(dir, docName)
	gitignorePath := filepath.Join(dir, gitignoreName)
	if !isOwnedDoc(dir, docName) {
		for _, path := range []string{docPath, gitignorePath} {
			msg, backupErr := backupIfPresent(path)
			if backupErr != nil {
				return backedUp, backupErr
			}
			if msg != "" {
				backedUp = append(backedUp, msg)
			}
		}
	}
	// The ignore lands first: writing the doc first and failing here
	// would leave untracked output on disk; reversed, a failure leaves at
	// worst an orphaned .gitignore that ignores itself.
	if err = ignore.Ensure(dir, docName, gitignoreName); err != nil {
		return backedUp, fmt.Errorf("gitignore for %q: %w", docName, err)
	}
	if err = writeFile(docPath, body); err != nil {
		return backedUp, fmt.Errorf("write %q: %w", docName, err)
	}
	return backedUp, nil
}
