package fieldshape

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func roleSuffixes() []string {
	return []string{
		"Logger", "Tracer", "Projector", "Repo", "Repository", "Client", "Store", "Service",
		"Publisher", "Sender", "Resolver", "Provider", "Gateway", "Dispatcher", "Notifier",
		"Auditor", "Clock", "Handler", "Reader", "Writer", "Factory", "Registry",
	}
}

func (found pair) excluded(cfg settings, interfaces map[string]bool, judge mirror.Judge) bool {
	if found.mirrors(judge) {
		return true
	}
	if cfg.skipSameName && found.left.owner.Name == found.right.owner.Name &&
		path.Dir(found.left.owner.Path) != path.Dir(found.right.owner.Path) {
		return true
	}
	if cfg.skipTagged && (found.left.owner.tagged || found.right.owner.tagged) {
		return true
	}
	if cfg.skipGeneric && found.onlyGeneric() {
		return true
	}
	if cfg.skipProjections &&
		(isProjection(found.left.owner.Name) || isProjection(found.right.owner.Name)) {
		return true
	}
	return cfg.skipDependencies && found.onlyDependencies(interfaces)
}

func (found pair) mirrors(judge mirror.Judge) bool {
	left, right := found.left.side(), found.right.side()
	return judge.CrossesBoundary(left, right) ||
		found.kind == kindWhole && judge.Intended(left, right, found.shared)
}

func projectionSuffixes() []string {
	return []string{
		"Deps", "Collaborators", "Options", "Params", "Listing", "Wiring", "Meta", "Front",
	}
}

func isProjection(name string) bool {
	if slices.ContainsFunc(projectionSuffixes(), func(suffix string) bool {
		return strings.HasSuffix(name, suffix)
	}) {
		return true
	}
	// A bare Entry is a domain noun; only a compound name marks a projection.
	return strings.HasSuffix(name, "Entry") && name != "Entry"
}

func genericNames() []string {
	return []string{
		"id", "name", "description", "file", "line", "message", "title", "url", "version",
		"code", "type", "path", "text", "kind",
	}
}

func (found pair) onlyGeneric() bool {
	generic := genericNames()
	for name := range found.shared {
		if !slices.Contains(generic, name) {
			return false
		}
	}
	return true
}

func (found pair) onlyDependencies(interfaces map[string]bool) bool {
	for name := range found.shared {
		if !isDependencyType(found.left.fields[name], interfaces) {
			return false
		}
	}
	return true
}

func isDependencyType(member entry, interfaces map[string]bool) bool {
	if member.kind == syntax.KindFunc || member.kind == syntax.KindInterface {
		return true
	}
	name := strings.TrimLeft(member.typ, "*[]")
	name = name[strings.LastIndex(name, ".")+1:]
	if bracket := strings.Index(name, "["); bracket > 0 {
		name = name[:bracket]
	}
	return interfaces[name] || slices.ContainsFunc(roleSuffixes(), func(role string) bool {
		return strings.HasSuffix(name, role)
	})
}
