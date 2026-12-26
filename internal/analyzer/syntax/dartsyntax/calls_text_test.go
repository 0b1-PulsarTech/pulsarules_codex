package dartsyntax

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectDartTextFacts(t *testing.T) {
	t.Parallel()

	const source = `void run(String name) {
  probe('Invalid session.');
  probe('Invalid ' 'session.');
  probe('${name} missing.');
  probe('at $name failed.');
  probe('at $name.');
  probe('at ${name}');
  probe('at ' '${name}' ' failed.');
  probe('at ' + name);
  probe(name);
}
`
	type argFact struct {
		isText      bool
		lead, trail string
	}
	testCases := []struct {
		name string
		line int
		want argFact
	}{
		{name: "plain", line: 2, want: argFact{true, "Invalid session.", "Invalid session."}},
		{name: "adjacent", line: 3, want: argFact{true, "Invalid session.", "Invalid session."}},
		{name: "interpolation at start", line: 4, want: argFact{true, "", " missing."}},
		{name: "interpolation in middle", line: 5, want: argFact{true, "at ", " failed."}},
		{name: "interpolation before period", line: 6, want: argFact{true, "at ", "."}},
		{name: "interpolation at end", line: 7, want: argFact{true, "at ", ""}},
		{name: "adjacent around interpolation", line: 8, want: argFact{true, "at ", " failed."}},
		{name: "plus concatenation", line: 9},
		{name: "identifier", line: 10},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
			if file == nil || file.ParseError != "" {
				t.Fatalf("file = %+v", file)
			}
			var call syntax.Call
			found := false
			for _, candidate := range file.Calls {
				if candidate.Name == "probe" && candidate.Line == testCase.line {
					call, found = candidate, true
					break
				}
			}
			if !found || len(call.Args) != 1 {
				t.Fatalf("line %d call = %+v", testCase.line, call)
			}
			arg := call.Args[0]
			got := argFact{arg.IsText, arg.Lead, arg.Trail}
			if got != testCase.want {
				t.Fatalf("text = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectDartConstructorCalls(t *testing.T) {
	t.Parallel()

	const source = `void run(String name) {
  final first = ValidationError('Invalid session');
  final second = const ValidationError('missing.');
  final third = ValidationError('at $name');
  final fourth = ValidationError(message: 'Invalid');
  final fifth = ValidationError('Invalid', cause: name);
  final sixth = new ValidationError('new message');
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	byLine := map[int]syntax.Call{}
	for _, call := range file.Calls {
		if call.Name == "ValidationError" {
			byLine[call.Line] = call
		}
	}
	if len(byLine) != 6 {
		t.Fatalf("ValidationError calls = %+v", byLine)
	}
	type callFact struct {
		receiver, keys, lead string
		isText               bool
		args                 int
	}
	testCases := []struct {
		name string
		line int
		want callFact
	}{
		{
			name: "const constructor",
			line: 3,
			want: callFact{lead: "missing.", isText: true, args: 1},
		},
		{
			name: "named constructor",
			line: 5,
			want: callFact{keys: "message", lead: "Invalid", isText: true, args: 1},
		},
		{
			name: "mixed constructor",
			line: 6,
			want: callFact{keys: "cause", lead: "Invalid", isText: true, args: 2},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got callFact
			if call := byLine[testCase.line]; len(call.Args) > 0 {
				got = callFact{
					receiver: call.Receiver,
					keys:     strings.Join(call.Keys, ","),
					lead:     call.Args[0].Lead,
					isText:   call.Args[0].IsText,
					args:     len(call.Args),
				}
			}
			if got != testCase.want {
				t.Fatalf("call = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
