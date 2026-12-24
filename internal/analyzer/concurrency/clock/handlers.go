package clock

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type latencySpans []syntax.Span

func latency(file *syntax.File) latencySpans {
	var spans latencySpans
	// A wait inside a function that answers a request is the latency a fake server simulates.
	for _, fn := range slices.Concat(file.Functions, file.Closures) {
		if answersRequest(file, fn) {
			spans = append(spans, syntax.Span{Line: fn.BodyStart, EndLine: fn.BodyEnd})
		}
	}
	return spans
}

func (spans latencySpans) hold(line int) bool {
	return slices.ContainsFunc(spans, func(span syntax.Span) bool {
		return line >= span.Line && line <= span.EndLine
	})
}

func answersRequest(file *syntax.File, fn syntax.Function) bool {
	if file.Language == language.Go {
		return slices.ContainsFunc(fn.ParamTypes, func(param syntax.ParamType) bool {
			return param.Type == "http.ResponseWriter"
		})
	}
	var params []string
	for _, name := range file.Names {
		if name.Kind == syntax.NameParameter && name.Line >= fn.Line && name.Line <= fn.BodyStart {
			params = append(params, name.Name)
		}
	}
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		if call.Line >= fn.BodyStart && call.Line <= fn.BodyEnd && answers(call, params) {
			return true
		}
	}
	return false
}

func answers(call syntax.Call, params []string) bool {
	root, rest, _ := strings.Cut(call.Receiver, ".")
	takesRequest := slices.Contains(params, "request") || slices.Contains(params, "req")
	switch {
	case call.Name == "send_response":
		return true
	case call.Name == "reply" && call.Receiver == "" && call.Package == "":
		return slices.Contains(params, "reply")
	// The Dart server writes through request.response rather than a parameter of its own.
	case (root == "request" || root == "req") && strings.HasPrefix(rest, "response"):
		return takesRequest
	case (root == "response" || root == "res" || root == "reply") && writesResponse(call):
		return slices.Contains(params, root)
	}
	return takesRequest && buildsResponse(call)
}

func writesResponse(call syntax.Call) bool {
	// A client reads a response with a json() that takes no argument.
	if call.Name == "json" {
		return len(call.Args) > 0
	}
	return slices.Contains([]string{"writeHead", "write", "end", "send", "status"}, call.Name)
}

func buildsResponse(call syntax.Call) bool {
	// A capital keeps waitForResponse, a client's wait, out of the response types.
	isType := func(name string) bool {
		return strings.HasSuffix(name, "Response") && unicode.IsUpper(rune(name[0]))
	}
	// Python names an imported callee with its path: web.json_response.
	lastPart := func(path string) string { return path[strings.LastIndex(path, ".")+1:] }
	name := lastPart(call.Name)
	return name == "json_response" || isType(name) || isType(lastPart(call.Receiver))
}
