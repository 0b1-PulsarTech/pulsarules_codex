package posture

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func (read reader) codex(dir string, intent Intent) Step {
	path := filepath.Join(dir, "AGENTS.md")
	step := Step{Host: HostCodex, Path: path, Action: ActionNone}
	if intent == IntentWrite {
		override, err := inspect(filepath.Join(dir, "AGENTS.override.md"))
		switch {
		case err != nil:
			return blocked(HostCodex, path, err.Error())
		case read.carries(string(override.content)):
			step.Action, step.Detail = ActionPresent, "in AGENTS.override.md"
			return step
		case len(bytes.TrimSpace(override.content)) > 0:
			return blocked(HostCodex, path, "AGENTS.override.md hides this file from Codex; "+
				"add the posture there or remove it")
		}
	}
	held, err := inspect(path)
	if err != nil {
		return blocked(HostCodex, path, err.Error())
	}
	region := ownedfile.PostureRegion()
	rest, block, err := region.Cut(held.content)
	if err != nil {
		return blocked(HostCodex, path,
			"keep one "+region.Begin+" line and one "+region.End+" line after it")
	}
	switch {
	case intent == IntentRemove && block == nil:
		step.Detail = "nothing of ours"
		return step
	case intent == IntentRemove:
		step.Action = ActionRemove
	case read.carries(string(rest)):
		step.Action, step.Detail = ActionPresent, "in your own text"
		if block != nil {
			step.Detail = "also outside our block, so it is read twice; " +
				"run posture --remove --target codex"
		}
		return step
	case block != nil && isCurrent(region, block, read.text):
		step.Detail = "up to date" + cutWarning(len(held.content))
		return step
	default:
		step.Action = ActionWrite
		// Only a new block grows the file: one newline of ours and the markers around the text.
		size := len(rest) + 1 + len(region.Block([]byte(read.text)))
		step.Detail = strings.TrimPrefix(cutWarning(size), "; ")
	}
	if held.isLocked() {
		return blocked(HostCodex, path, "read-only")
	}
	return step
}

func cutWarning(size int) string {
	// Codex's default for the instruction files it loads.
	const readLimit = 32 * 1024
	if size <= readLimit {
		return ""
	}
	return fmt.Sprintf("; the file is %d bytes and codex may cut it after %d, where the posture is",
		size, readLimit)
}

func isCurrent(region ownedfile.Region, block []byte, text string) bool {
	inside, _, err := region.Inside(block)
	return err == nil && string(bytes.ReplaceAll(inside, []byte("\r\n"), []byte("\n"))) == text
}

func applyCodex(step Step, text string, ledger *ownedfile.Ledger) error {
	held, err := inspect(step.Path)
	if err != nil {
		return err
	}
	region := ownedfile.PostureRegion()
	rest, block, err := region.Cut(held.content)
	if err != nil {
		return fmt.Errorf("read %q: %w", step.Path, err)
	}
	// Whatever the block holds beyond our text may be the user's, so a copy stays.
	if block != nil && !isCurrent(region, block, text) {
		backup, backupErr := ownedfile.CopyAside(step.Path, held.content, held.mode)
		if backupErr != nil {
			return backupErr
		}
		ledger.AddBackup("the posture block of " + step.Path + " changed; a copy is in " + backup)
	}
	ours := region.Block([]byte(text))
	switch {
	case step.Action == ActionWrite && !held.exists:
		return writeThrough(step.Path, ours, held.mode)
	case step.Action == ActionWrite && block == nil:
		return writeThrough(step.Path, region.Append(held.content, ours), held.mode)
	case step.Action == ActionWrite:
		page, replaceErr := region.Replace(held.content, []byte(text))
		if replaceErr != nil {
			return fmt.Errorf("render %q: %w", step.Path, replaceErr)
		}
		return writeThrough(step.Path, page, held.mode)
	// The block with nothing around it is a file we made; a link to it stays for its owner.
	case bytes.Equal(held.content, block):
		if err = os.Remove(ownedfile.FollowLinks(step.Path)); err != nil {
			return fmt.Errorf("remove %q: %w", step.Path, err)
		}
		return nil
	default:
		return writeThrough(step.Path, rest, held.mode)
	}
}
