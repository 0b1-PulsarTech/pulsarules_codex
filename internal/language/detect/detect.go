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
	Set      Set
	Modules  Modules
	Unmarked Set
}

func Detect(root string, opts Options) (Result, error) {
	listed, err := listFiles(root, opts)
	if err != nil {
		return Result{}, err
	}
	res := classify(listed.files, opts.MaxDepth, listed.reach)
	if res.Set.Empty() {
		res.Unmarked = unmarked(listed.files)
	}
	return res, nil
}
