package clock

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	latencyLines map[int]bool

	handlerScan struct {
		funcs  []syntax.Function
		params map[int][]string
	}
)

func latency(file *syntax.File) latencyLines {
	scan := newHandlerScan(file)
	lines := latencyLines{}
	// A wait inside a function that answers a request is the latency a fake server simulates.
	for _, idx := range scan.handlers(file) {
		for line := scan.funcs[idx].BodyStart; line <= scan.funcs[idx].BodyEnd; line++ {
			// In doubt the wait stays flagged, so a line two functions share is not simulated.
			if !scan.isShared(idx, line) {
				lines[line] = true
			}
		}
	}
	return lines
}

func newHandlerScan(file *syntax.File) handlerScan {
	scan := handlerScan{
		funcs:  slices.Concat(file.Functions, file.Closures),
		params: map[int][]string{},
	}
	for _, name := range file.Names {
		if name.Kind != syntax.NameParameter {
			continue
		}
		owner, found := scan.innermost(func(idx int) bool {
			return name.Line >= scan.funcs[idx].Line && name.Line <= scan.funcs[idx].BodyStart
		})
		if found {
			scan.params[owner] = append(scan.params[owner], name.Name)
		}
	}
	return scan
}

func (scan handlerScan) innermost(keep func(idx int) bool) (int, bool) {
	// Facts carry no columns, so two functions of one size leave the owner unknown.
	found, tied, size := 0, false, -1
	for idx, fn := range scan.funcs {
		if !keep(idx) {
			continue
		}
		switch span := fn.BodyEnd - fn.Line; {
		case size < 0 || span < size:
			found, tied, size = idx, false, span
		case span == size:
			tied = true
		}
	}
	return found, size >= 0 && !tied
}

func (scan handlerScan) enclosing(line int) func(idx int) bool {
	return func(idx int) bool {
		return line >= scan.funcs[idx].Line && line <= scan.funcs[idx].BodyEnd
	}
}

func (scan handlerScan) isShared(handler, line int) bool {
	// Inside the handler's first and last lines only nested functions can begin or end.
	own := scan.funcs[handler]
	if line != own.Line && line != own.BodyEnd {
		return false
	}
	for idx, other := range scan.funcs {
		if idx != handler && (other.Line == line || other.BodyEnd == line) {
			return true
		}
	}
	return false
}

func (scan handlerScan) handlers(file *syntax.File) []int {
	var found []int
	if file.Language == language.Go {
		for idx, fn := range scan.funcs {
			if slices.ContainsFunc(fn.ParamTypes, func(param syntax.ParamType) bool {
				return param.Type == "http.ResponseWriter"
			}) {
				found = append(found, idx)
			}
		}
		return found
	}
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		idx, answers := scan.answerer(call)
		// A test waits for itself, whatever it builds or writes.
		if answers && !scan.funcs[idx].Test {
			found = append(found, idx)
		}
	}
	return found
}

func (scan handlerScan) answerer(call syntax.Call) (int, bool) {
	root, rest, _ := strings.Cut(call.Receiver, ".")
	switch {
	case call.Name == "send_response":
		// Any client can have a send_response; http.server answers from a do_ method.
		idx, found := scan.innermost(scan.enclosing(call.Line))
		return idx, found && call.Receiver == "self" &&
			strings.HasPrefix(scan.funcs[idx].Name, "do_")
	case call.Name == "reply" && call.Receiver == "" && call.Package == "":
		return scan.declarer(call.Line, "reply")
	// The Dart server writes through request.response rather than a parameter of its own.
	case (root == "request" || root == "req") && rest == "response" && writesStream(call):
		return scan.declarer(call.Line, root)
	case (root == "response" || root == "res" || root == "reply") && writesResponse(call):
		return scan.declarer(call.Line, root)
	}
	return scan.returnedAnswer(call)
}

func (scan handlerScan) declarer(line int, param string) (int, bool) {
	enclosing := scan.enclosing(line)
	// A callback without the parameter answers for the function it closes over.
	return scan.innermost(func(idx int) bool {
		return enclosing(idx) && slices.Contains(scan.params[idx], param)
	})
}

func (scan handlerScan) returnedAnswer(call syntax.Call) (int, bool) {
	// A response handed to a mock is not an answer: the handler returns what it builds.
	if !call.IsReturned || !buildsResponse(call) {
		return 0, false
	}
	idx, found := scan.innermost(scan.enclosing(call.Line))
	params := scan.params[idx]
	return idx, found && len(params) == 1 && (params[0] == "request" || params[0] == "req")
}

func writesStream(call syntax.Call) bool {
	return slices.Contains(
		[]string{"write", "writeln", "writeAll", "add", "addStream", "close"},
		call.Name,
	)
}

func writesResponse(call syntax.Call) bool {
	// A client reads a response with a json() or a status() that takes no argument.
	if call.Name == "json" || call.Name == "status" {
		return len(call.Args) > 0
	}
	return slices.Contains([]string{"writeHead", "write", "end", "send"}, call.Name)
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
