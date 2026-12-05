package movepurity

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "commit-move-purity"

const ParamMinSimilarity = "min_similarity"

var _ pass.Analyzer = (*Analyzer)(nil)

type Analyzer struct {
	schema   pass.Schema[settings]
	reader   gitReader
	reporter finding.Reporter
}

func NewAnalyzer(reader gitReader) *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reader:   reader,
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if len(ctx.StagedRenames) == 0 {
		return nil
	}
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	minSimilarity := cfg.minSimilarity

	var moves *moveContext
	if analyzer.reader != nil {
		moves = newMoveContext(analyzer.reader, ctx.StagedRenames)
	}
	var findings []finding.Finding
	const gitRenameFloor = 50
	for _, rename := range ctx.StagedRenames {
		if rename.Score < gitRenameFloor {
			continue
		}
		if hit, ok := renameFinding(moves, analyzer.reporter, rename, minSimilarity); ok {
			findings = append(findings, hit)
		}
	}
	edits, unlinks := unrelatedStagedEdits(moves, ctx.ChangedFiles, ctx.StagedRenames)
	for _, unlink := range unlinks {
		findings = append(
			findings,
			unlinksLoadFinding(analyzer.reporter, unlink, moves.unlinked[unlink]),
		)
	}
	if len(edits) > 0 {
		findings = append(
			findings,
			mixedChangesetFinding(analyzer.reporter, len(ctx.StagedRenames), len(edits)),
		)
	}
	return findings
}

func renameFinding(
	moves *moveContext,
	reporter finding.Reporter,
	rename pass.Rename,
	minSimilarity int,
) (finding.Finding, bool) {
	isLow := rename.Score < minSimilarity
	if moves == nil {
		return notPureMoveFinding(reporter, rename), isLow
	}
	got := moves.renameVerdict(rename)
	switch {
	case got == verdictPure:
		return finding.Finding{}, false
	case got == verdictClauseOnly:
		return relocationUnsafeFinding(
			reporter,
			rename,
			"differs only by mechanical package/import fixups but is",
		), true
	case got == verdictEmbeds:
		return moves.embedFinding(reporter, rename, "move every file the pattern covers in the "+
			"same commit, and keep the new location free of other files"), true
	case got == verdictCovered:
		return moves.embedFinding(reporter, rename, "commit this rename on its own and say in "+
			"its message which embedded files it adds or removes"), true
	case got == verdictStrands:
		return strandsCompiledFinding(reporter, rename, moves.stranded[rename.NewPath]), true
	case isLow:
		return notPureMoveFinding(reporter, rename), true
	case got == verdictUnsafe:
		return relocationUnsafeFinding(reporter, rename, "is byte-identical but"), true
	case got == verdictInclusion:
		return inclusionChangeFinding(reporter, rename), true
	case got == verdictUnlinksLoad:
		return unlinksLoadFinding(reporter, rename.NewPath, moves.unlinked[rename.NewPath]), true
	}
	// A failed git read lands here too: reporting beats a silent false negative.
	return renameCarriesEditFinding(reporter, rename), true
}

func (moves *moveContext) embedFinding(
	reporter finding.Reporter,
	rename pass.Rename,
	advice string,
) finding.Finding {
	dir := moves.embedDirs[rename.NewPath]
	if dir == "." {
		dir = "the module root"
	}
	message := fmt.Sprintf(
		"move of %s -> %s changes the files a //go:embed pattern in %s includes",
		rename.OldPath, rename.NewPath, dir,
	)
	if unread := moves.embedUnread[rename.NewPath]; unread != "" {
		failure := "could not be read or parsed"
		if strings.HasSuffix(unread, "/") {
			failure = "could not be listed"
		}
		message = fmt.Sprintf(
			"move of %s -> %s may change the files a //go:embed pattern in %s includes: %s %s",
			rename.OldPath, rename.NewPath, dir, unread, failure,
		)
		advice = "fix that file, or commit this rename on its own"
	}
	return reporter.At(rename.NewPath, 0, message, advice)
}

func unrelatedStagedEdits(
	moves *moveContext,
	changes []pass.FileChange,
	renames []pass.Rename,
) (edits []pass.FileChange, unlinks []string) {
	// Git status keys a rename by its new path, so both sides of a pair are skipped.
	inRename := make(map[string]bool, len(renames)*2)
	for _, rename := range renames {
		inRename[rename.OldPath] = true
		inRename[rename.NewPath] = true
	}

	for _, change := range changes {
		changed := change.Path
		if !change.Staged || inRename[changed] {
			continue
		}
		got := verdictEdited
		if moves != nil {
			got = moves.importChangeVerdict(changed)
		}
		switch got {
		case verdictPure:
		case verdictUnlinksLoad:
			unlinks = append(unlinks, changed)
		default:
			edits = append(edits, change)
		}
	}
	return edits, unlinks
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "commits",
		Summary:  "a staged rename that is not a pure move",
		Severity: "warning",
		Schema:   schema(),
	}
}
