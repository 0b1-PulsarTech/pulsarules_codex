package urlescape

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/urlescape/splice"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	keyOnly = -1
	anyType = "*"
)

type sink struct {
	library, holder, callee string
	arg                     int
	key                     string
	start                   splice.Start
}

type words struct {
	dialect splice.Dialect
	sinks   []sink
	format  sink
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

func safeTypes() []string {
	return []string{
		"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
		"uintptr", "float32", "float64", "bool", "number", "bigint", "boolean", "float",
		"double", "num", "uuid.UUID", "UUID",
	}
}

func goWords() words {
	const web, net = "net/http", "net/url"
	return words{
		dialect: splice.Dialect{Quotes: "\"`"},
		sinks: []sink{
			{library: web, callee: "NewRequest", arg: 1},
			{library: web, callee: "NewRequestWithContext", arg: 2},
			{library: web, callee: "Get"},
			{library: web, callee: "Head"},
			{library: web, callee: "Post"},
			{library: web, callee: "PostForm"},
			{library: net, callee: "Parse"},
			{library: net, callee: "ParseRequestURI"},
			{callee: anyType, arg: keyOnly, key: "Path", start: splice.FromPath},
		},
		format: sink{library: "fmt", callee: "Sprintf"},
	}
}

func scriptWords() words {
	return words{
		dialect: splice.Dialect{Quotes: "'\"`", Templated: "`", Open: "${"},
		sinks:   []sink{{callee: "fetch"}, {callee: "URL"}},
	}
}

func pythonWords() words {
	verbs := []string{"get", "post", "put", "patch", "delete", "head", "options"}
	sinks := make([]sink, 0, 2*len(verbs)+2)
	for _, library := range []string{"requests", "httpx"} {
		for _, callee := range verbs {
			sinks = append(sinks, sink{library: library, callee: callee, key: "url"})
		}
		sinks = append(sinks, sink{library: library, callee: "request", arg: 1, key: "url"})
	}
	return words{
		dialect: splice.Dialect{Quotes: "'\"", FString: true, Open: "{"},
		sinks:   sinks,
	}
}

func dartWords() words {
	return words{
		dialect: splice.Dialect{Quotes: "'\"", Templated: "'\"", Open: "${", Bare: true},
		sinks: []sink{
			{holder: "Uri", callee: "parse"},
			{callee: "Uri", arg: keyOnly, key: "path", start: splice.FromPath},
			{holder: "Uri", callee: "https", arg: 1, start: splice.FromPath},
			{holder: "Uri", callee: "http", arg: 1, start: splice.FromPath},
		},
	}
}
