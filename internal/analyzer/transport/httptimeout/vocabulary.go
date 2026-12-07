package httptimeout

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type need struct {
	key     string
	only    string
	chain   string
	options int
	never   bool
}

type target struct {
	pkg, name string
	need      need
}

type words struct {
	targets []target
	values  []target
	clients target
	methods []string
	call    need
	hint    string
}

func vocabulary(lang language.ID) (words, bool) {
	switch lang {
	case language.Go:
		return goWords(), true
	case language.Python:
		return pythonWords(), true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return scriptWords(), true
	case language.Dart:
		return dartWords(), true
	}
	return words{}, false
}

func goWords() words {
	const pkg = "net/http"
	never := need{never: true}
	helpers := []string{"Get", "Post", "Head", "PostForm"}
	targets := make([]target, 0, len(helpers)+1)
	targets = append(targets, target{pkg, "Client", need{key: "Timeout"}})
	for _, name := range helpers {
		targets = append(targets, target{pkg, name, never})
	}
	return words{
		targets: targets,
		values:  []target{{pkg, "DefaultClient", never}},
		hint: "build one http.Client with a Timeout in the infra gateway, or mark a " +
			"streaming client with pulsarules:streaming <reason>",
	}
}

func pythonWords() words {
	timeout := need{key: "timeout"}
	verbs := []string{"get", "post", "put", "patch", "delete", "head", "options", "request"}
	unbounded := need{key: "timeout", only: "None"}
	libraries := []target{{"requests", "", timeout}, {"httpx", "", unbounded}}
	targets := []target{
		{"httpx", "Client", unbounded},
		{"httpx", "AsyncClient", unbounded},
		{"httpx", "stream", unbounded},
	}
	targets = slices.Grow(targets, len(libraries)*len(verbs))
	for _, library := range libraries {
		for _, name := range verbs {
			targets = append(targets, target{library.pkg, name, library.need})
		}
	}
	return words{
		targets: targets,
		hint: "pass timeout=... to requests; httpx has a 5s default, so drop timeout=None " +
			"or mark a streaming call with pulsarules:streaming <reason>",
	}
}

func scriptWords() words {
	return words{
		targets: []target{{"", "fetch", need{key: "signal", options: 2}}},
		hint: "pass { signal: AbortSignal.timeout(ms) } as the options, or mark a " +
			"streaming call with pulsarules:streaming <reason>",
	}
}

func dartWords() words {
	const pkg = "package:http/http.dart"
	chained := need{chain: "timeout"}
	methods := []string{"get", "post", "put", "patch", "delete", "head", "read", "readBytes"}
	targets := make([]target, 0, len(methods))
	for _, name := range methods {
		targets = append(targets, target{pkg, name, chained})
	}
	return words{
		targets: targets,
		clients: target{pkg, "Client", chained},
		methods: methods,
		call:    chained,
		hint: "chain .timeout(Duration(...)) on the returned Future, or mark a streaming " +
			"call with pulsarules:streaming <reason>",
	}
}

func (spec need) lacks(call syntax.Call) bool {
	switch {
	case spec.never:
		return true
	case spec.chain != "":
		return !slices.Contains(call.Chain, spec.chain)
	case spec.only != "":
		return slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
			return arg.Key == spec.key && arg.Text == spec.only
		})
	}
	opaque := slices.ContainsFunc(call.Keys, func(key string) bool {
		return key == "**" || key == "..." || key == "*"
	})
	if opaque || slices.Contains(call.Keys, spec.key) {
		return false
	}
	return spec.options == 0 || len(call.Args) < spec.options || len(call.Keys) > 0
}
