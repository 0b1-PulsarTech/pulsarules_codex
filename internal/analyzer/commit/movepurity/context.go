package movepurity

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/dartsrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/specsrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/gosrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type (
	moveContext struct {
		dirMoves    map[string]string
		moved       map[string]bool
		relocated   map[string]bool
		movedTo     map[string]string
		renames     []pass.Rename
		head        *snapshot
		staged      *snapshot
		declared    map[pkgKey]map[string]bool
		left        map[scopeKey]map[string]bool
		taken       map[scopeKey]map[string]bool
		owned       map[declScope]map[string]bool
		dirNames    map[string]dirPackages
		unlinked    map[string]string
		stranded    map[string]string
		embedDirs   map[string]string
		embedUnread map[string]string
		infos       []gosrc.MoveInfo
		dartRoots   map[*snapshot]dartsrc.Roots
	}
	pkgKey struct {
		dir, pkg string
	}
	scopeKey struct {
		scope declScope
		pkg   string
	}
)

func newMoveContext(reader gitReader, renames []pass.Rename) *moveContext {
	moves := &moveContext{
		dirMoves:    make(map[string]string, len(renames)),
		moved:       make(map[string]bool, len(renames)*2),
		relocated:   map[string]bool{},
		movedTo:     make(map[string]string, len(renames)),
		renames:     renames,
		head:        newSnapshot(reader, vcs.Head),
		staged:      newSnapshot(reader, vcs.Staged),
		declared:    map[pkgKey]map[string]bool{},
		left:        map[scopeKey]map[string]bool{},
		taken:       map[scopeKey]map[string]bool{},
		owned:       map[declScope]map[string]bool{},
		dirNames:    map[string]dirPackages{},
		unlinked:    map[string]string{},
		stranded:    map[string]string{},
		embedDirs:   map[string]string{},
		embedUnread: map[string]string{},
		dartRoots:   map[*snapshot]dartsrc.Roots{},
	}
	for _, rename := range renames {
		dirs := renameDirs(rename)
		moves.dirMoves[dirs.oldDir] = dirs.newDir
		moves.moved[rename.OldPath] = true
		moves.moved[rename.NewPath] = true
		moves.movedTo[rename.OldPath] = rename.NewPath
		if dirs.oldDir != dirs.newDir {
			moves.relocated[rename.OldPath] = true
			moves.relocated[rename.NewPath] = true
		}
	}
	return moves
}

func (moves *moveContext) declaredIn(dir, pkg string) map[string]bool {
	return cached(moves.declared, pkgKey{dir: dir, pkg: pkg}, func() map[string]bool {
		set := map[string]bool{}
		head, headErr := moves.head.dir(dir)
		staged, stagedErr := moves.staged.dir(dir)
		if headErr != nil || stagedErr != nil {
			return set
		}
		for _, file := range head {
			if isProductionGo(file) && !moves.moved[file] && slices.Contains(staged, file) {
				moves.head.addDecls(file, pkg, set)
			}
		}
		return set
	})
}

func (moves *moveContext) moveInfos() []gosrc.MoveInfo {
	if moves.infos != nil {
		return moves.infos
	}
	byDirs := map[dirPair]*gosrc.MoveInfo{}
	moves.infos = []gosrc.MoveInfo{}
	for _, rename := range moves.renames {
		if !isGoFile(rename.OldPath) || !isGoFile(rename.NewPath) ||
			testfile.IsGoTest(rename.OldPath) {
			continue
		}
		_, oldErr := moves.head.blob(rename.OldPath)
		_, newErr := moves.staged.blob(rename.NewPath)
		if oldErr != nil || newErr != nil {
			continue
		}
		dirs := renameDirs(rename)
		moved, ok := byDirs[dirs]
		if !ok {
			oldPkg, _ := moves.head.clause(rename.OldPath)
			newPkg, _ := moves.staged.clause(rename.NewPath)
			oldFull := moves.head.module(dirs.oldDir).ImportPath(dirs.oldDir)
			newFull := moves.staged.module(dirs.newDir).ImportPath(dirs.newDir)
			moved = &gosrc.MoveInfo{
				Old:   gosrc.MoveSide{Dir: dirs.oldDir, Full: oldFull, Pkg: oldPkg},
				New:   gosrc.MoveSide{Dir: dirs.newDir, Full: newFull, Pkg: newPkg},
				Decls: map[string]bool{},
			}
			byDirs[dirs] = moved
		}
		moves.head.addDecls(rename.OldPath, moved.Old.Pkg, moved.Decls)
	}
	for _, moved := range byDirs {
		moves.infos = append(moves.infos, *moved)
	}
	slices.SortFunc(moves.infos, compareMoves)
	return moves.infos
}

func (moves *moveContext) rootsOf(snap *snapshot) dartsrc.Roots {
	return cached(moves.dartRoots, snap, func() dartsrc.Roots {
		files, err := snap.tree(".")
		if err != nil {
			return dartsrc.Roots{}
		}
		return dartsrc.BuildRoots(files, snap.blob)
	})
}

func (moves *moveContext) specEdit(edit fileEdit) verdict {
	family := specsrc.Family(edit.oldPath)
	if family == "" || family != specsrc.Family(edit.newPath) {
		return verdictEdited
	}
	oldSrc, oldErr := moves.head.blob(edit.oldPath)
	newSrc, newErr := moves.staged.blob(edit.newPath)
	oldFile, isOldParsed := specsrc.Parse(edit.oldPath, oldSrc)
	newFile, isNewParsed := specsrc.Parse(edit.newPath, newSrc)
	if oldErr != nil || newErr != nil || !isOldParsed || !isNewParsed {
		return verdictEdited
	}
	isEquivalent, rewrites := specsrc.Equivalent(
		specsrc.Source{
			File: oldFile, Path: edit.oldPath,
			Aliases: specsrc.AliasStems(edit.oldPath, moves.head.readBytes),
		},
		specsrc.Source{
			File: newFile, Path: edit.newPath,
			Aliases: specsrc.AliasStems(edit.newPath, moves.staged.readBytes),
		},
		moves.stemFollows,
	)
	if isEquivalent && (rewrites > 0 || edit.isSame) {
		return verdictPure
	}
	return verdictEdited
}

func (moves *moveContext) stemFollows(oldStem, newStem string) bool {
	for oldPath, newPath := range moves.movedTo {
		if specsrc.StemOf(oldPath) == oldStem {
			return specsrc.StemOf(newPath) == newStem
		}
	}
	return newStem == oldStem
}
