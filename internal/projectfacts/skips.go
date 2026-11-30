package projectfacts

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func (res *Resolver) WalkSkipNames() []string { return slices.Clone(res.walkNames()) }

func (res *Resolver) GitSkipNames() []string { return slices.Clone(res.gitNames()) }

func (res *Resolver) WalkSkips() source.SkipSet { return source.NewSkipSet(res.walkNames()) }

func (res *Resolver) GitSkips() source.SkipSet { return source.NewSkipSet(res.gitNames()) }

func (res *Resolver) merged(base []string) []string {
	// Git ignore already hides build output, so the git list keeps the generic names.
	if res.in.Config != nil {
		base = slices.Concat(base, res.in.Config.SkipDirs)
	}
	slices.Sort(base)
	return slices.Compact(base)
}
