package movepurity

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/gosrc"
)

func compareMoves(first, second gosrc.MoveInfo) int {
	return cmp.Or(
		strings.Compare(first.Old.Dir, second.Old.Dir),
		strings.Compare(first.New.Dir, second.New.Dir),
	)
}

func (moves *moveContext) renameRules(
	oldFile, newFile gosrc.File, scope *gosrc.ImportScope, dirs dirPair,
) []gosrc.QualRule {
	oldDir, newDir := dirs.oldDir, dirs.newDir
	oldFull, newFull := scope.OldMod.ImportPath(oldDir), scope.NewMod.ImportPath(newDir)
	scope.DropOK, scope.AddOK = nil, nil
	if newFull != "" {
		scope.DropOK = []string{newFull}
	}
	if oldFull != "" {
		scope.AddOK = []string{oldFull}
	}
	var rules []gosrc.QualRule
	if name := gosrc.LocalName(newFile.Imports, oldFull, oldFile.Pkg); name != "" {
		rules = append(rules, gosrc.QualRule{
			NewQual: name,
			Declared: func(ident string) bool {
				return moves.declaredIn(oldDir, oldFile.Pkg)[ident]
			},
		})
	}
	if name := gosrc.LocalName(oldFile.Imports, newFull, newFile.Pkg); name != "" {
		rules = append(rules, gosrc.QualRule{
			OldQual: name,
			Declared: func(ident string) bool {
				return moves.declaredIn(newDir, newFile.Pkg)[ident]
			},
		})
	}
	return rules
}

func (moves *moveContext) dependantRules(
	oldFile, newFile gosrc.File, scope *gosrc.ImportScope, dir string,
) []gosrc.QualRule {
	var rules []gosrc.QualRule
	for _, moved := range moves.moveInfos() {
		if moved.Old.Full != "" {
			scope.DropOK = append(scope.DropOK, moved.Old.Full)
		}
		if moved.New.Full != "" {
			scope.AddOK = append(scope.AddOK, moved.New.Full)
		}
		oldName := gosrc.LocalName(oldFile.Imports, moved.Old.Full, moved.Old.Pkg)
		newName := gosrc.LocalName(newFile.Imports, moved.New.Full, moved.New.Pkg)
		declared := func(ident string) bool { return moved.Decls[ident] }
		if dir == moved.Old.Dir && oldFile.Pkg == moved.Old.Pkg && newName != "" {
			rules = append(rules, gosrc.QualRule{NewQual: newName, Declared: declared})
		}
		if dir == moved.New.Dir && oldFile.Pkg == moved.New.Pkg && oldName != "" {
			rules = append(rules, gosrc.QualRule{OldQual: oldName, Declared: declared})
		}
		if oldName != "" && newName != "" {
			rules = append(
				rules,
				gosrc.QualRule{OldQual: oldName, NewQual: newName, Declared: declared},
			)
		}
	}
	return slices.Clip(rules)
}

type settings struct {
	minSimilarity int
}

func schema() pass.Schema[settings] {
	const defaultMinSimilarity = 90
	return pass.NewSchema(
		pass.Int(
			ParamMinSimilarity, "git similarity percent below which a rename is not a pure move",
			defaultMinSimilarity,
			func(cfg *settings, value int) { cfg.minSimilarity = value },
		).LoosensWhenLowered(),
	)
}
