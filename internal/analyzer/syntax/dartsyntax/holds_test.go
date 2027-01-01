package dartsyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type holdCase struct {
	name string
	body string
	want []syntax.Hold
}

func checkHolds(t *testing.T, testCases []holdCase) {
	t.Helper()
	const head = "import 'dart:io';\nFuture<void> run(File file, String path, Sink sink) async {\n"
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			content := head + testCase.body + "}\n"
			got := summarizeInline(t, map[string]string{"lib/a.dart": content})["lib/a.dart"]
			isEmpty := len(got.Holds) == 0 && len(testCase.want) == 0
			if got.ParseError != "" || !isEmpty && !reflect.DeepEqual(got.Holds, testCase.want) {
				t.Fatalf("holds = %+v (%s), want %+v", got.Holds, got.ParseError, testCase.want)
			}
		})
	}
}

func onFile(name string, uses ...string) []syntax.Hold {
	return []syntax.Hold{{Line: 3, Name: name, Receiver: "file", Handle: "handle", Uses: uses}}
}

func TestSummarizeHolds(t *testing.T) {
	t.Parallel()

	const open = "final handle = await file.open();\n"
	checkHolds(t, []holdCase{
		{
			name: "an awaited handle read",
			body: open + "await handle.read(10);\n",
			want: onFile("open", "read"),
		},
		{
			name: "a write sink", body: "final handle = file.openWrite();\nhandle.write('x');\n",
			want: onFile("openWrite", "write"),
		},
		{
			name: "a file built from a path",
			body: "final handle = File(path).openSync();\nhandle.lockSync();\nhandle.unlockSync();\n",
			want: []syntax.Hold{{
				Line: 3, Name: "openSync", Receiver: "File(path)", Via: "File.openSync",
				Handle: "handle", Uses: []string{"lockSync", "unlockSync"},
			}},
		},
		{
			name: "closed in a finally block",
			body: open + "try {\n} finally {\n  await handle.close();\n}\n",
			want: onFile("open", "close"),
		},
		{
			name: "piped into",
			body: "final handle = file.openWrite();\nsink.pipe(handle);\n",
			want: []syntax.Hold{{
				Line: 3, Name: "openWrite", Receiver: "file", Handle: "handle",
				Given: []string{"sink.pipe"},
			}},
		},
		{
			name: "methods taken as values",
			body: "final handle = file.openWrite();\nsink.listen(handle.add, onDone: handle.close);\n",
			want: onFile("openWrite", "add@value", "close@value"),
		},
		{
			name: "a named argument and a comparison",
			body: "var handle;\nhandle = file.openSync();\nif (handle == null) {}\nsend(to: handle);\n",
			want: []syntax.Hold{{
				Line: 4, Name: "openSync", Receiver: "file", Handle: "handle",
				Given: []string{"send#to"},
			}},
		},
	})
}

func TestSummarizeHolds_Dropped(t *testing.T) {
	t.Parallel()

	const open = "final handle = await file.open();\n"
	checkHolds(t, []holdCase{
		{name: "kept in a field", body: "_sink = file.openWrite();\n"},
		{name: "returned", body: open + "return handle;\n"},
		{name: "used by a closure", body: open + "onDone(() => handle.close());\n"},
		{name: "a cascade on the open", body: "final handle = file.openWrite()..write('x');\n"},
		{
			name: "a cascade on the name",
			body: "final handle = file.openWrite();\nhandle..write('x');\n",
		},
		{name: "assigned to another name", body: open + "final other = handle;\n"},
		{name: "kept in a list", body: open + "send([handle]);\n"},
		{name: "interpolated", body: open + "print('$handle');\n"},
		{
			name: "kept by a chained assignment",
			body: "var handle;\n_sink = handle = file.openWrite();\n",
		},
		{name: "called", body: open + "handle();\n"},
		{name: "a parameter", body: "file = file.openSync();\n"},
		{name: "declared outside", body: "handle = file.openSync();\n"},
	})
}
