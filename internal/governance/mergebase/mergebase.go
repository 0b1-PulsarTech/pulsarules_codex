package mergebase

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/prepush"
)

type Comparison struct {
	Home         *vcs.Repository
	Commit       string
	LinterConfig string
	Analyze      func(governance.Repository, governance.Request) findings.Report
}

type Result struct {
	Report findings.Report
	Hidden int
	// What did not run at the merge base, so its old findings may show as new.
	NotRun []finding.Unavailable
}

func (comparison Comparison) New(
	req governance.Request, head findings.Report,
) (Result, error) {
	if len(head.Findings) == 0 {
		return Result{Report: head}, nil
	}
	renames, err := comparison.Home.RenamesSince(comparison.Commit)
	if err != nil {
		return Result{}, fmt.Errorf("compare with the merge base: %w", err)
	}
	result := Result{Report: head}
	err = prepush.AtCommit(comparison.Home, comparison.Commit, func(base prepush.Pushed) error {
		if adoptErr := base.Adopt(comparison.LinterConfig); adoptErr != nil {
			return fmt.Errorf("carry the linter config: %w", adoptErr)
		}
		tree := os.DirFS(base.Root())
		then := req
		then.Status = &vcs.Status{Changes: filesThen(tree, req.Status.Changes, renames)}
		past := comparison.Analyze(base, then)
		result.Report.Findings = baseline.Since(
			baseline.Past{
				Hits: past.Findings, Units: past.Syntax.Get,
				Source:  baseline.NewDirSource(base.Root(), nil),
				Renames: namesNow(renames),
			},
			baseline.Side{
				Hits: head.Findings, Units: head.Syntax.Get,
				Source: baseline.NewDirSource(comparison.Home.Root(), head.Staged),
			},
		)
		result.Hidden = len(head.Findings) - len(result.Report.Findings)
		result.NotRun = past.NotRun
		if len(result.Report.Findings) > 0 {
			result.Report.Gaps = slices.Concat(head.Gaps, baseGaps(past.Gaps, head.Gaps))
		}
		return nil
	})
	if err != nil {
		return Result{}, fmt.Errorf("judge the merge base: %w", err)
	}
	return result, nil
}

func baseGaps(past, head []string) []string {
	var found []string
	for _, gap := range past {
		// What the head could not read either has no finding to take for a new one.
		if !slices.Contains(head, gap) {
			found = append(found, "the merge base, so an old finding may be listed as new: "+gap)
		}
	}
	return found
}

func namesNow(renames []vcs.Rename) map[string]string {
	names := make(map[string]string, len(renames))
	for _, rename := range renames {
		names[rename.OldPath] = rename.NewPath
	}
	return names
}

func filesThen(tree fs.FS, changes []vcs.Change, renames []vcs.Rename) []vcs.Change {
	names := make(map[string]string, len(renames))
	for _, rename := range renames {
		names[rename.NewPath] = rename.OldPath
	}
	var then []vcs.Change
	isListed := map[string]bool{}
	add := func(file string) {
		if file != "" && !isListed[file] {
			isListed[file] = true
			then = append(then, vcs.Change{Path: file, Extension: language.Extension(file)})
		}
	}
	for _, change := range changes {
		file := change.Path
		if old, isRenamed := names[file]; isRenamed {
			file = old
		}
		if _, err := fs.Stat(tree, file); errors.Is(err, fs.ErrNotExist) {
			// A directory with a new file is judged as a whole, so one of its files stands for it.
			file = sibling(tree, file)
		}
		add(file)
	}
	return then
}

func sibling(tree fs.FS, file string) string {
	dir := path.Dir(file)
	entries, err := fs.ReadDir(tree, dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() &&
			language.Extension(entry.Name()) == language.Extension(file) {
			return path.Join(dir, entry.Name())
		}
	}
	return ""
}
