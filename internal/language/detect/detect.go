package detect

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

const DefaultMaxDepth = 3

type Options struct {
	Lister   Lister
	MaxDepth int
	// ListSkips filters a git listing; WalkSkips prunes the walk, also when a listing fails.
	ListSkips source.SkipSet
	WalkSkips source.SkipSet
}

type Result struct {
	Set     Set
	Modules Modules
	// OnlyUntargeted: tracked files exist and none is in a language a skill targets.
	OnlyUntargeted bool
}

func Detect(root string, opts Options) (Result, error) {
	files, reach, err := listFiles(root, opts)
	if err != nil {
		return Result{}, err
	}
	res := classify(files, opts.MaxDepth, reach)
	res.OnlyUntargeted = res.Set.Empty() && onlyUntargeted(files)
	return res, nil
}
