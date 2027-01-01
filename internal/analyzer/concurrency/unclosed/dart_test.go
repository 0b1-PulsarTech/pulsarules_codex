package unclosed

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyze_DartWarns(t *testing.T) {
	t.Parallel()

	runDart(t, []spotCase{
		{
			name:    "D1 read",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = await file.open();\n  await handle.read(10);\n}\n",
			want:    []string{"lib/a.dart:3"},
		},
		{
			name:    "D2 write",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final out = file.openWrite();\n  out.write(path);\n}\n",
			want:    []string{"lib/a.dart:3"},
		},
		{
			name:    "D3 locked and unlocked",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = File(path).openSync();\n  handle.lockSync();\n  handle.unlockSync();\n}\n",
			want:    []string{"lib/a.dart:3"},
		},
		{
			name:    "prefixed library",
			path:    "lib/a.dart",
			content: "import 'dart:io' as io;\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = await io.File(path).open();\n  await handle.read(10);\n}\n",
			want:    []string{"lib/a.dart:3"},
		},
		{
			name:    "receiver name ending in file",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = await logFile.open();\n  await handle.read(10);\n}\n",
			want:    []string{"lib/a.dart:3"},
		},
	})
}

func TestAnalyze_DartStaysQuiet(t *testing.T) {
	t.Parallel()

	runDart(t, []spotCase{
		{
			name:    "a chained assignment keeps it on the class",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  IOSink out;\n  _sink = out = file.openWrite();\n  out.write(\"x\");\n}\n",
		},
		{
			name:    "a write handed over as a value",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final out = file.openWrite();\n  source.listen(out.add);\n}\n",
		},
		{
			name:    "the same handle returned by a seek",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final handle = await file.open();\n  return handle.setPosition(0);\n}\n",
		},
		{
			name:    "the same handle passed on by a write",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final handle = await file.open();\n  await handle.writeString(\"x\").then((same) => same.close());\n}\n",
		},
		{
			name:    "a profile is no file",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final page = profile.open();\n  page.write(\"x\");\n}\n",
		},
		{
			name:    "a lock kept on purpose",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final handle = await file.open();\n  handle.lockSync();\n}\n",
		},
		{
			name:    "an awaited lock kept on purpose",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<Object?> f(File file, IOSink sink, Stream<List<int>> source, Object profile) async {\n  final handle = await file.open();\n  await handle.lock();\n}\n",
		},
		{
			name:    "D4 finally close",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = await file.open();\n  try {\n    await handle.read(10);\n  } finally {\n    await handle.close();\n  }\n}\n",
		},
		{
			name:    "D5 piped into",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final out = file.openWrite();\n  await source.pipe(out);\n}\n",
		},
		{
			name:    "D6 stored",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  _sink = file.openWrite();\n}\n",
		},
		{
			name:    "D6 returned",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final handle = await file.open();\n  return handle;\n}\n",
		},
		{
			name:    "D7 listen with close",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final out = file.openWrite();\n  source.listen(out.add, onDone: out.close);\n}\n",
		},
		{
			name:    "D8 cascade",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final out = file.openWrite()..write('x');\n}\n",
		},
		{
			name:    "D9 other resources",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final bytes = sink.transform(decoder);\n  final socket = await Socket.connect(path, 1);\n  final client = HttpClient();\n}\n",
		},
		{
			name:    "D10 dialog",
			path:    "lib/a.dart",
			content: "import 'dart:io';\nFuture<void> f(File file, String path, IOSink sink, Stream<List<int>> source) async {\n  final answer = await dialog.open();\n  await answer.read(10);\n}\n",
		},
	})
}

func runDart(t *testing.T, testCases []spotCase) {
	t.Helper()
	runIn(t, dartfixture.Context, testCases)
}
