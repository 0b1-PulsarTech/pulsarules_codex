package steer

import (
	"os"
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectroot"
)

type SourceFile struct{ Rel, Text string }

type Env interface {
	HasLanguage(id language.ID) bool
	PreSearch() hookcfg.PreSearch
	Steering() hookcfg.Steering
	ServerFor(host projectfacts.Host, command string) (string, bool)
	ServerArgs(host projectfacts.Host, command string) []string
	Deferred(host projectfacts.Host, command string) bool
	Resolve(cwd, target string) (string, bool)
	Worktree(cwd, target string) (Linked, bool)
	Source(cwd, target string) (SourceFile, bool)
	NearestLanguage(rel string, ids []string) (string, bool)
}

type Facts struct {
	Root     string
	Resolver func() *projectfacts.Resolver
}

func (set Facts) HasLanguage(id language.ID) bool { return set.Resolver().HasLanguage(id) }

func (set Facts) PreSearch() hookcfg.PreSearch { return set.Resolver().Hooks().Search() }

func (set Facts) Steering() hookcfg.Steering { return set.Resolver().Hooks().Steering }

func (set Facts) ServerFor(host projectfacts.Host, command string) (string, bool) {
	return set.Resolver().MCP().For(host).ForCommand(command)
}

func (set Facts) ServerArgs(host projectfacts.Host, command string) []string {
	servers := set.Resolver().MCP().For(host)
	name, found := servers.ForCommand(command)
	if !found {
		return nil
	}
	srv, _ := servers.Get(name)
	return srv.Args
}

func (set Facts) Deferred(host projectfacts.Host, command string) bool {
	servers := set.Resolver().MCP().For(host)
	name, found := servers.ForCommand(command)
	if !found {
		return false
	}
	srv, _ := servers.Get(name)
	return !srv.AlwaysLoad
}

func (set Facts) NearestLanguage(rel string, ids []string) (string, bool) {
	langs, err := set.Resolver().Languages()
	if err != nil {
		return "", false
	}
	candidates := make([]language.ID, 0, len(ids))
	for _, id := range ids {
		candidates = append(candidates, language.ID(id))
	}
	nearest, ok := langs.Nearest(rel, candidates)
	return string(nearest), ok
}

func (set Facts) Resolve(cwd, target string) (string, bool) {
	if set.Root == "" {
		return "", false
	}
	full := joinUnder(joinUnder(set.Root, cwd), target)
	inside, err := projectroot.ResolveInside(set.Root, full)
	if err != nil {
		return "", false
	}
	rel, ok := set.relative(inside)
	if !ok || set.Resolver().WalkSkips().SkipsPath(path.Join(rel, "x")) {
		return "", false
	}
	return rel, true
}

func joinUnder(base, target string) string {
	if target == "" {
		return base
	}
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(base, target)
}

func (set Facts) relative(inside string) (string, bool) {
	root, err := filepath.Abs(set.Root)
	if err != nil {
		return "", false
	}
	if resolved, evalErr := filepath.EvalSymlinks(root); evalErr == nil {
		root = resolved
	}
	rel, err := filepath.Rel(root, inside)
	return filepath.ToSlash(rel), err == nil
}

func (set Facts) Source(cwd, target string) (SourceFile, bool) {
	rel, found := set.Resolve(cwd, target)
	if !found {
		return SourceFile{}, false
	}
	full := filepath.Join(set.Root, rel)
	if projectroot.StatGate(full) != "" {
		return SourceFile{}, false
	}
	raw, err := os.ReadFile(full) //nolint:gosec // Resolve kept the path inside the project.
	if err != nil {
		return SourceFile{}, false
	}
	return SourceFile{Rel: rel, Text: string(raw)}, true
}
