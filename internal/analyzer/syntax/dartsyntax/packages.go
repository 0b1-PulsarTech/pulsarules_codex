package dartsyntax

import (
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/dartsrc"
)

type pubspec struct{ name, dir string }

func withPackages(requests []request, read func(string) ([]byte, bool)) []request {
	if read == nil {
		return requests
	}
	known := map[string]pubspec{}
	out := make([]request, len(requests))
	for idx, item := range requests {
		owner := ownerOf(path.Dir(item.Path), read, known)
		item.PkgName, item.PkgDir = owner.name, owner.dir
		out[idx] = item
	}
	return out
}

func ownerOf(dir string, read func(string) ([]byte, bool), known map[string]pubspec) pubspec {
	if owner, isKnown := known[dir]; isKnown {
		return owner
	}
	var owner pubspec
	if content, isRead := read(path.Join(dir, "pubspec.yaml")); isRead {
		owner = pubspec{name: dartsrc.PackageName(string(content)), dir: dirOrEmpty(dir)}
	} else if dir != "." && dir != "/" {
		owner = ownerOf(path.Dir(dir), read, known)
	}
	known[dir] = owner
	return owner
}

func dirOrEmpty(dir string) string {
	if dir == "." {
		return ""
	}
	return dir
}
