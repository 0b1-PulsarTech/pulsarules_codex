package projectfacts

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

type Origin string

const (
	OriginDetected Origin = "detected"
	OriginConfig   Origin = "config"
	OriginFlag     Origin = "flag"
)

type Languages struct {
	Set      detect.Set
	Modules  detect.Modules
	Origin   Origin
	Detected detect.Set
	// Plain is what a run with no language flag finds in the tree, after exclude_languages.
	Plain detect.Set
	// NeutralOnly: detection found tracked files but none in a language a skill targets.
	NeutralOnly bool
}

func (langs Languages) Has(id language.ID) bool { return langs.Set.Has(id) }

func (langs Languages) ModuleFor(relPath string, id language.ID) (string, bool) {
	if !langs.Set.Has(id) {
		return "", false
	}
	return langs.Modules.Nearest(id, relPath)
}

func (langs Languages) Nearest(relPath string, ids []language.ID) (language.ID, bool) {
	// The deepest module root above relPath wins; two languages at one depth are no answer.
	best, bestDepth, tied := language.ID(""), -1, false
	for _, id := range ids {
		root, ok := langs.ModuleFor(relPath, id)
		if !ok {
			continue
		}
		depth := strings.Count(root, "/") + 1
		if root == "." {
			depth = 0
		}
		switch {
		case depth > bestDepth:
			best, bestDepth, tied = id, depth, false
		case depth == bestDepth:
			tied = true
		}
	}
	return best, bestDepth >= 0 && !tied
}

func (res *Resolver) HasLanguage(id language.ID) bool {
	langs, err := res.Languages()
	return err == nil && langs.Has(id)
}

func (res *Resolver) buildLanguages() (Languages, error) {
	opts := detect.Options{
		Lister:    res.in.Lister,
		MaxDepth:  detect.DefaultMaxDepth,
		ListSkips: res.GitSkips(),
		WalkSkips: res.WalkSkips(),
	}
	if cfg := res.in.Config; cfg != nil && cfg.LanguageDepth != nil {
		opts.MaxDepth = *cfg.LanguageDepth
	}
	found, err := detect.Detect(res.in.Root, opts)
	if err != nil {
		return Languages{}, fmt.Errorf("detect languages: %w", err)
	}
	set, origin, err := res.chosen(found.Set)
	if err != nil {
		return Languages{}, err
	}
	chosen := set
	set, err = res.withoutExcluded(set)
	if err != nil {
		return Languages{}, err
	}
	plain, err := res.withoutExcluded(found.Set)
	if err != nil {
		return Languages{}, err
	}
	return Languages{
		Set: set, Modules: found.Modules, Origin: origin, Detected: found.Set, Plain: plain,
		NeutralOnly: isNone(res.in.Override) || (!chosen.Empty() && set.Empty()) ||
			(origin == OriginDetected && found.OnlyUntargeted),
	}, nil
}

func (res *Resolver) chosen(detected detect.Set) (detect.Set, Origin, error) {
	if isNone(res.in.Override) {
		return detect.Set{}, OriginFlag, nil
	}
	// A non-nil empty override is a flag given with no names, which still wins.
	if res.in.Override != nil {
		set, err := detect.ParseNames(res.in.Override)
		if err != nil {
			return detect.Set{}, "", fmt.Errorf("parse language override: %w", err)
		}
		return set, OriginFlag, nil
	}
	if cfg := res.in.Config; cfg != nil && len(cfg.Languages) > 0 {
		set, err := detect.ParseNames(cfg.Languages)
		if err != nil {
			return detect.Set{}, "", fmt.Errorf("parse languages key: %w", err)
		}
		return set, OriginConfig, nil
	}
	return detected, OriginDetected, nil
}

func isNone(override []string) bool {
	return len(override) == 1 && strings.EqualFold(override[0], "none")
}

func (res *Resolver) withoutExcluded(set detect.Set) (detect.Set, error) {
	if res.in.Config == nil || len(res.in.Config.ExcludeLanguages) == 0 {
		return set, nil
	}
	excluded, err := detect.ParseNames(res.in.Config.ExcludeLanguages)
	if err != nil {
		return detect.Set{}, fmt.Errorf("parse exclude_languages key: %w", err)
	}
	kept := make([]language.ID, 0, len(set.Sorted()))
	for _, id := range set.Sorted() {
		if !excluded.Has(id) {
			kept = append(kept, id)
		}
	}
	return detect.NewSet(kept...), nil
}
