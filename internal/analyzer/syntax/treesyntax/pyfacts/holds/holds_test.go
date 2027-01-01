package holds

import (
	"reflect"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type collectCase struct {
	name  string
	lines []string
	want  []syntax.Hold
}

func checkCollect(t *testing.T, testCases []collectCase) {
	t.Helper()
	const head = "import json, os, io, zipfile, aiofiles, gzip as gz\nfrom pathlib import Path\n" +
		"from gzip import open as gopen\nasync def run(path, self):\n"
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(head + "    " + strings.Join(testCase.lines, "\n    ") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func builtin(uses, given []string) []syntax.Hold {
	return []syntax.Hold{{Line: 5, Name: "open", Handle: "handle", Uses: uses, Given: given}}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	const open = "handle = open(path)"
	checkCollect(t, []collectCase{
		{
			name:  "a file handed to a reader of the library",
			lines: []string{open, "return json.load(handle)"},
			want:  builtin(nil, []string{"json.load"}),
		},
		{
			name:  "a file walked by a loop",
			lines: []string{open, "for line in handle:", "    pass"},
			want:  builtin([]string{"@iter"}, nil),
		},
		{
			name:  "a zip archive listed",
			lines: []string{"archive = zipfile.ZipFile(path)", "return archive.namelist()"},
			want: []syntax.Hold{{
				Line: 5, Package: "zipfile", Name: "ZipFile", Receiver: "zipfile",
				Handle: "archive", Uses: []string{"namelist"},
			}},
		},
		{
			name: "an awaited open",
			lines: []string{
				"handle = await aiofiles.open(path)", "await handle.read()",
			},
			want: []syntax.Hold{{
				Line: 5, Package: "aiofiles", Name: "open", Receiver: "aiofiles",
				Handle: "handle", Uses: []string{"read"},
			}},
		},
		{
			name:  "a named argument",
			lines: []string{open, "print(path, file=handle)"},
			want:  builtin(nil, []string{"print#file"}),
		},
		{
			name:  "a cleanup registered with the method",
			lines: []string{open, "self.addCleanup(handle.close)"},
			want:  builtin([]string{"close@value"}, nil),
		},
		{
			name:  "a comparison and a new write",
			lines: []string{open, "if handle is None:", "    handle = None"},
			want:  builtin(nil, nil),
		},
		{
			name:  "a second name for the open",
			lines: []string{"handle = gopen(path)"},
			want:  []syntax.Hold{{Line: 5, Package: "gzip", Name: "open", Handle: "handle"}},
		},
		{
			name:  "a module alias",
			lines: []string{"handle = gz.open(path)"},
			want: []syntax.Hold{
				{Line: 5, Package: "gzip", Name: "open", Receiver: "gz", Handle: "handle"},
			},
		},
		{
			name:  "a path object",
			lines: []string{"handle = Path(path).open()"},
			want:  []syntax.Hold{{Line: 5, Via: "Path.open", Handle: "handle"}},
		},
		{
			name:  "a path held in a variable",
			lines: []string{"handle = path.open()"},
			want:  []syntax.Hold{{Line: 5, Name: "open", Receiver: "path", Handle: "handle"}},
		},
	})
}

func TestCollect_Dropped(t *testing.T) {
	t.Parallel()

	const open = "handle = open(path)"
	checkCollect(t, []collectCase{
		{
			name:  "a with statement opens it",
			lines: []string{"with open(path) as handle:", "    pass"},
		},
		{name: "a with statement takes it", lines: []string{open, "with handle:", "    pass"}},
		{name: "returned", lines: []string{open, "return handle"}},
		{name: "yielded", lines: []string{open, "yield handle"}},
		{name: "kept on self", lines: []string{open, "self.handle = handle"}},
		{name: "assigned to self", lines: []string{"self.handle = open(path)"}},
		{name: "a declared global", lines: []string{"global handle", open}},
		{
			name:  "a variable of an outer function",
			lines: []string{"def inner():", "    nonlocal handle", "    handle = open(path)"},
		},
		{name: "a parameter", lines: []string{"path = open(path)"}},
		{name: "a generator keeps it", lines: []string{open, "return (line for line in handle)"}},
		{
			name:  "a list comprehension reads it",
			lines: []string{open, "return [line for line in handle]"},
		},
		{name: "a lambda uses it", lines: []string{open, "self.defer(lambda: handle.close())"}},
		{
			name:  "a closure defined before the open",
			lines: []string{"def done():", "    handle.close()", open, "return done"},
		},
		{name: "kept in a list", lines: []string{open, "self.files.append([handle])"}},
		{name: "a membership test", lines: []string{open, "return path in handle"}},
		{name: "kept by a chained assignment", lines: []string{"self.out = handle = open(path)"}},
		{name: "called", lines: []string{open, "handle()"}},
		{
			name:  "passed to a callee with no name",
			lines: []string{open, "self.handlers[0](handle)"},
		},
		{name: "a class body", lines: []string{"class Config:", "    handle = open(path)"}},
	})
}
