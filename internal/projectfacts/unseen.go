package projectfacts

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func (res *Resolver) Unseen() (detect.Unseen, error) {
	var absent []string
	if res.in.Absent != nil {
		var err error
		if absent, err = res.in.Absent(); err != nil {
			return detect.Unseen{}, fmt.Errorf("find absent files: %w", err)
		}
	}
	unseen, err := detect.FindUnseen(res.in.Root, res.detectOptions(), absent)
	if err != nil {
		return detect.Unseen{}, fmt.Errorf("look past detection: %w", err)
	}
	return unseen, nil
}

func (res *Resolver) detectOptions() detect.Options {
	opts := detect.Options{
		Lister:    res.in.Lister,
		MaxDepth:  detect.DefaultMaxDepth,
		ListSkips: res.GitSkips(),
		WalkSkips: res.WalkSkips(),
	}
	if cfg := res.in.Config; cfg != nil && cfg.LanguageDepth != nil {
		opts.MaxDepth = *cfg.LanguageDepth
	}
	return opts
}
