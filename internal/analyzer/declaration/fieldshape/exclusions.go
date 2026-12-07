package fieldshape

import (
	"path"
	"slices"
	"strings"
)

func roleSuffixes() []string {
	return []string{
		"Logger", "Tracer", "Projector", "Repo", "Repository", "Client", "Store", "Service",
		"Publisher", "Sender", "Resolver", "Provider", "Gateway", "Dispatcher", "Notifier",
		"Auditor", "Clock", "Handler", "Reader", "Writer", "Factory", "Registry",
	}
}

func (found pair) excluded(cfg settings, interfaces map[string]bool) bool {
	if cfg.skipSameName && found.left.owner.name == found.right.owner.name &&
		path.Dir(found.left.owner.path) != path.Dir(found.right.owner.path) {
		return true
	}
	return cfg.skipDependencies && found.onlyDependencies(interfaces)
}

func (found pair) onlyDependencies(interfaces map[string]bool) bool {
	for name := range found.shared {
		if !isDependencyType(found.left.items[name], interfaces) {
			return false
		}
	}
	return true
}

func isDependencyType(typ string, interfaces map[string]bool) bool {
	if strings.HasPrefix(typ, "func(") || strings.HasPrefix(typ, "interface{") ||
		strings.HasPrefix(typ, "interface {") {
		return true
	}
	name := strings.TrimLeft(typ, "*[]")
	name = name[strings.LastIndex(name, ".")+1:]
	if bracket := strings.Index(name, "["); bracket > 0 {
		name = name[:bracket]
	}
	return interfaces[name] || slices.ContainsFunc(roleSuffixes(), func(role string) bool {
		return strings.HasSuffix(name, role)
	})
}
