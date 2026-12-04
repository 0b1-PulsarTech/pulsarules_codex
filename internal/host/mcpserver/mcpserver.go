package mcpserver

import (
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Server struct {
	Name       string
	Command    string
	Args       []string
	Env        map[string]string
	AlwaysLoad bool
	Pin        Pinned
	// Languages are the ones a resolved shared server serves, set only by Resolve.
	Languages []language.ID
}

func ServerFor(id language.ID) (Server, bool) {
	route, ok := routes()[id]
	if !ok {
		return Server{}, false
	}
	srv := catalogue()[route.Server]
	if route.Backing.Pin.Binary != "" {
		srv.Args = []string{route.Backing.arg(id)}
	}
	return srv, true
}

func CompanionFor(id language.ID) (Server, bool) {
	names := companions()[id]
	if len(names) == 0 {
		return Server{}, false
	}
	return catalogue()[names[0]], true
}

func LanguagesServedBy(server string) []language.ID {
	var served []language.ID
	for id, route := range routes() {
		if route.Server == server {
			served = append(served, id)
		}
	}
	slices.Sort(served)
	return served
}

func Languages() []language.ID {
	return slices.Sorted(maps.Keys(routes()))
}

func ManagedNames() []string {
	return slices.Sorted(maps.Keys(catalogue()))
}

func IsManaged(name, command string) bool {
	srv, ok := catalogue()[name]
	return ok && srv.Command == command
}

func InstallFor(name string) string {
	srv, ok := catalogue()[name]
	if !ok {
		return ""
	}
	return srv.Pin.installCommand(srv.Pin.Version)
}
