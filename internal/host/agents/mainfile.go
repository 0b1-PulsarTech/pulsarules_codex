package agents

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func linkedToMain(dir string) (mainPath string, isLinked bool, err error) {
	target := landing(filepath.Join(dir, FileName))
	if target == filepath.Join(resolved(dir), FileName) {
		return "", false, nil
	}
	// Git places the link; while it cannot answer, writing through it may reach the main file.
	if _, err = vcs.CommonDir(dir); errors.Is(err, vcs.ErrNoRepository) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("tell where the %s link leads: %w", FileName, err)
	}
	if counterpart, ok := inMainCheckout(dir); ok && counterpart != resolved(dir) {
		mainPath = filepath.Join(counterpart, FileName)
		if target == landing(mainPath) {
			return mainPath, true, nil
		}
	}
	if filepath.Base(target) != FileName {
		return "", false, nil
	}
	var isTwin bool
	if isTwin, err = isTwinDir(dir, filepath.Dir(target)); err != nil {
		return "", false, fmt.Errorf("tell where the %s link leads: %w", FileName, err)
	}
	if !isTwin {
		return "", false, nil
	}
	return target, true, nil
}

func isTwinDir(dir, other string) (isTwin bool, err error) {
	// A folder that is not there has no repository to ask about.
	if _, err = os.Stat(other); errors.Is(err, fs.ErrNotExist) || resolved(dir) == resolved(other) {
		return false, nil
	}
	// A submodule and a bare repository have no main folder to name, yet share their checkouts.
	var there, here string
	there, err = vcs.CommonDir(other)
	if errors.Is(err, vcs.ErrNoRepository) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	here, err = vcs.CommonDir(dir)
	if err != nil || resolved(here) != resolved(there) {
		return false, err
	}
	inside, isInside := insideCheckout(dir)
	otherInside, isOtherInside := insideCheckout(other)
	return isInside && isOtherInside && inside == otherInside, nil
}

func insideCheckout(dir string) (inside string, ok bool) {
	repo, err := vcs.Open(dir)
	if err != nil {
		return "", false
	}
	inside, err = filepath.Rel(resolved(repo.Root()), resolved(dir))
	return inside, err == nil
}

func projectName(dir string) string {
	// A worktree carries its branch's name, which would rewrite the title in every one.
	if counterpart, ok := inMainCheckout(dir); ok && counterpart != resolved(dir) {
		return filepath.Base(counterpart)
	}
	return filepath.Base(dir)
}

func inMainCheckout(dir string) (counterpart string, ok bool) {
	gitDir, err := vcs.CommonDir(dir)
	if err != nil || filepath.Base(gitDir) != ".git" {
		return "", false
	}
	var inside string
	if inside, ok = insideCheckout(dir); !ok {
		return "", false
	}
	return filepath.Join(filepath.Dir(resolved(gitDir)), inside), true
}

func resolved(path string) string {
	if actual, err := filepath.EvalSymlinks(path); err == nil {
		return actual
	}
	return filepath.Clean(path)
}

func landing(path string) string {
	// Followed by hand, so a link to a file nobody has written yet still names it.
	const maxHops = 40
	for range maxHops {
		target, err := os.Readlink(path)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(resolved(filepath.Dir(path)), target)
		}
		path = target
	}
	return filepath.Join(resolved(filepath.Dir(path)), filepath.Base(path))
}
