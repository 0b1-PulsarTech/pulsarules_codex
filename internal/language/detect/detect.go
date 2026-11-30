package detect

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

const DefaultMaxDepth = 3

type Options struct {
	Lister   Lister
	MaxDepth int
	Skips    source.SkipSet
}

type Result struct {
	Set     Set
	Modules Modules
}

func Detect(root string, opts Options) (Result, error) {
	files, reach, err := listFiles(root, opts)
	if err != nil {
		return Result{}, err
	}
	return classify(files, opts.MaxDepth, reach), nil
}

func scan(root string, maxDepth int) (Set, error) {
	res, err := Detect(root, Options{MaxDepth: maxDepth})
	return res.Set, err
}
