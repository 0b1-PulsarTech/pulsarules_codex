package tssyntax

import (
	"context"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type holdCase struct {
	name, path, source string
	want               []syntax.Hold
}

func checkHolds(t *testing.T, testCases []holdCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files, err := New().Summarize(context.Background(), syntax.Corpus{
				Sources: []syntax.Source{{Path: testCase.path, Content: []byte(testCase.source)}},
				Read:    func(string) ([]byte, bool) { return nil, false },
			})
			if err != nil {
				t.Fatalf("summarize: %v", err)
			}
			file := files[testCase.path]
			if file.ParseError != "" || !reflect.DeepEqual(file.Holds, testCase.want) {
				t.Fatalf("holds = %+v (%s), want %+v", file.Holds, file.ParseError, testCase.want)
			}
		})
	}
}

func fsOpen(line int, given ...string) syntax.Hold {
	return syntax.Hold{
		Line:     line,
		Package:  "node:fs",
		Name:     "openSync",
		Receiver: "fs",
		Handle:   "handle",
		Given:    given,
	}
}

func TestSummarizeHolds(t *testing.T) {
	t.Parallel()

	const head = "import fs from \"node:fs\";\nfunction run(path, buffer) {\n"
	const read = "\tconst handle = fs.openSync(path, \"r\");\n\tfs.readSync(handle, buffer);\n}\n"
	checkHolds(t, []holdCase{
		{
			name: "a descriptor read and left open", path: "a.ts", source: head + read,
			want: []syntax.Hold{fsOpen(3, "node:fs.readSync")},
		},
		{
			name: "the same in a svelte script", path: "a.svelte",
			source: "<script>\n" + head + read + "</script>\n",
			want:   []syntax.Hold{fsOpen(4, "node:fs.readSync")},
		},
		{
			name: "a write stream written", path: "a.js",
			source: head + "\tconst out = fs.createWriteStream(path);\n\tout.write(buffer);\n}\n",
			want: []syntax.Hold{{
				Line: 3, Package: "node:fs", Name: "createWriteStream", Receiver: "fs",
				Handle: "out", Uses: []string{"write"},
			}},
		},
		{
			name: "an awaited handle", path: "a.ts",
			source: "import fsp from \"node:fs/promises\";\nasync function run(path) {\n" +
				"\tconst handle = await fsp.open(path);\n\tawait handle.read();\n}\n",
			want: []syntax.Hold{{
				Line: 3, Package: "node:fs/promises", Name: "open", Receiver: "fsp",
				Handle: "handle", Uses: []string{"read"},
			}},
		},
		{
			name:   "a handle declared first",
			path:   "a.ts",
			source: head + "\tlet handle;\n\thandle = fs.openSync(path)!;\n\tif (handle === 0) {}\n}\n",
			want:   []syntax.Hold{fsOpen(4)},
		},
		{
			name: "a jsdoc cast", path: "a.js",
			source: head + "\tconst handle = /** @type {number} */ (fs.openSync(path));\n" +
				"\tfs.closeSync(handle);\n}\n",
			want: []syntax.Hold{fsOpen(3, "node:fs.closeSync")},
		},
		{
			name: "a required module keeps its receiver", path: "a.js",
			source: "const fs = require(\"fs\");\nfunction run(path) {\n" +
				"\tconst handle = fs.openSync(path);\n}\n",
			want: []syntax.Hold{{
				Line: 3, Name: "openSync", Receiver: "fs", Handle: "handle",
			}},
		},
	})
}

func TestSummarizeHolds_Dropped(t *testing.T) {
	t.Parallel()

	const head = "import fs from \"node:fs\";\nfunction run(path, source) {\n"
	const open = "\tconst handle = fs.openSync(path);\n"
	drop := func(name, body string) holdCase {
		return holdCase{name: name, path: "a.ts", source: head + body + "}\n"}
	}
	checkHolds(t, []holdCase{
		drop("disposed with await using", "\tawait using handle = await fs.promises.open(path);\n"),
		drop("disposed with using", "\tusing handle = fs.openSync(path);\n"),
		drop("closed in a listener", open+"\thandle.on(\"finish\", () => handle.close());\n"),
		drop("piped into", open+"\tsource.pipe(handle);\n\thandle.x = 1;\n\treturn handle;\n"),
		drop("returned in an object", open+"\treturn { handle };\n"),
		drop("kept on this", open+"\tthis.handle = handle;\n"),
		drop("assigned to another name", open+"\tconst other = handle;\n"),
		drop("cast to another type", open+"\t(handle as any).read();\n"),
		drop("read by index", open+"\thandle[0];\n"),
		drop(
			"kept by a chained assignment",
			"\tlet handle;\n\tthis.out = handle = fs.openSync(path);\n",
		),
		drop("called", open+"\thandle();\n"),
		drop("handed to a constructor", open+"\tnew Reader(handle);\n"),
		drop("walked by a loop", open+"\tfor (const line of handle) {}\n"),
		drop("declared outside the function", "\thandle = fs.openSync(path);\n"),
		drop("a parameter", "\tpath = fs.openSync(path);\n"),
		{
			name: "a module binding", path: "a.ts",
			source: "import fs from \"node:fs\";\nconst handle = fs.openSync(\"a\");\n",
		},
		{
			name: "a class field", path: "a.ts",
			source: "import fs from \"node:fs\";\nclass A {\n\thandle = fs.openSync(\"a\");\n}\n",
		},
	})
}
