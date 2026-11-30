package projectfacts

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func (res *Resolver) WalkSkipNames() []string { return slices.Clone(res.walkNames()) }

func (res *Resolver) GitSkipNames() []string { return slices.Clone(res.gitNames()) }

func (res *Resolver) WalkSkips() source.SkipSet { return source.NewSkipSet(res.walkNames()) }

func (res *Resolver) GitSkips() source.SkipSet { return source.NewSkipSet(res.gitNames()) }

func SkipSets(extra []string) (walk, git source.SkipSet) {
	// The one place a skip list is built, for callers that hold only the extra names.
	return source.NewSkipSet(mergeSkipNames(source.DefaultSkipDirs(), extra)),
		source.NewSkipSet(mergeSkipNames(source.GitSkipDirs(), extra))
}

func (res *Resolver) merged(base []string) []string {
	// Git ignore already hides build output, so the git list keeps the generic names.
	if res.in.Config == nil {
		return mergeSkipNames(base, nil)
	}
	return mergeSkipNames(base, res.in.Config.SkipDirs)
}

func mergeSkipNames(base, extra []string) []string {
	names := slices.Concat(base, extra)
	slices.Sort(names)
	return slices.Compact(names)
}
