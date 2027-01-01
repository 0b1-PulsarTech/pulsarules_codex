package unclosed

import (
	"testing"
)

func TestAnalyze_ScriptWarns(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "required module",
			path:    "a.js",
			content: "const fs = require(\"fs\");\nfunction f(path, buffer) {\n  const handle = fs.openSync(path);\n  fs.readSync(handle, buffer);\n}\n",
			want:    []string{"a.js:3"},
		},
		{
			name:    "required module under another name",
			path:    "a.js",
			content: "const files = require(\"node:fs\");\nfunction f(path) {\n  const out = files.createWriteStream(path);\n  out.write(\"x\");\n}\n",
			want:    []string{"a.js:3"},
		},
		{
			name:    "S1 descriptor read",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const handle = fs.openSync(path, \"r\");\n  fs.readSync(handle, buffer);\n}\n",
			want:    []string{"a.ts:3"},
		},
		{
			name:    "S2 write stream",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const out = fs.createWriteStream(path);\n  out.write(\"x\");\n}\n",
			want:    []string{"a.ts:3"},
		},
		{
			name:    "S3 promises open",
			path:    "a.ts",
			content: "import fsp from \"node:fs/promises\";\nasync function f(path) {\n  const handle = await fsp.open(path);\n  await handle.read();\n}\n",
			want:    []string{"a.ts:3"},
		},
		{
			name:    "S4 svelte script",
			path:    "a.svelte",
			content: "<script>\n  import fs from \"node:fs\";\n  function f(path, buffer) {\n    const handle = fs.openSync(path, \"r\");\n    fs.readSync(handle, buffer);\n  }\n</script>\n",
			want:    []string{"a.svelte:4"},
		},
		{
			name:    "named import",
			path:    "a.js",
			content: "import { openSync } from \"fs\";\nfunction f(path, buffer) {\n  const handle = openSync(path);\n}\n",
			want:    []string{"a.js:3"},
		},
		{
			name:    "promises member of fs",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nasync function f(path) {\n  const handle = await fs.promises.open(path);\n  await handle.read();\n}\n",
			want:    []string{"a.ts:3"},
		},
		{
			name:    "deno open",
			path:    "a.ts",
			content: "async function f(path, buffer) {\n  const handle = await Deno.open(path);\n  await handle.read(buffer);\n}\n",
			want:    []string{"a.ts:2"},
		},
	})
}

func TestAnalyze_ScriptStaysQuiet(t *testing.T) {
	t.Parallel()

	runSpots(t, []spotCase{
		{
			name:    "a chained assignment keeps it on this",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path) {\n  let out;\n  this.out = out = fs.createWriteStream(path);\n  out.write(\"x\");\n}\n",
		},
		{
			name:    "an assignment returned",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path) {\n  let fd;\n  return (fd = fs.openSync(path));\n}\n",
		},
		{
			name:    "a write handed over as a value",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, listen) {\n  const out = fs.createWriteStream(path);\n  listen(out.write);\n}\n",
		},
		{
			name:    "a listener chained into a pipe",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, source, fail) {\n  const out = fs.createWriteStream(path);\n  source.pipe(out.on(\"error\", fail));\n}\n",
		},
		{
			name:    "a listener chained into a return",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, fail) {\n  const out = fs.createWriteStream(path);\n  return out.once(\"error\", fail);\n}\n",
		},
		{
			name:    "S5 finally close",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const handle = fs.openSync(path, \"r\");\n  try {\n    fs.readSync(handle, buffer);\n  } finally {\n    fs.closeSync(handle);\n  }\n}\n",
		},
		{
			name:    "S6 await using",
			path:    "a.ts",
			content: "import fsp from \"node:fs/promises\";\nasync function f(path) {\n  await using handle = await fsp.open(path);\n  await handle.read();\n}\n",
		},
		{
			name:    "S7 ended",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const out = fs.createWriteStream(path);\n  out.write(\"x\");\n  out.end();\n}\n",
		},
		{
			name:    "S7 closed on finish",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const out = fs.createWriteStream(path);\n  out.on(\"finish\", () => out.close());\n}\n",
		},
		{
			name:    "S8 piped",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const out = fs.createWriteStream(path);\n  buffer.pipe(out);\n}\n",
		},
		{
			name:    "S9 returned",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const handle = fs.openSync(path);\n  return { handle };\n}\n",
		},
		{
			name:    "S9 stored",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const handle = fs.openSync(path);\n  this.handle = handle;\n}\n",
		},
		{
			name:    "S10 read stream",
			path:    "a.ts",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const input = fs.createReadStream(path);\n  input.on(\"data\", use);\n}\n",
		},
		{
			name:    "S11 sockets",
			path:    "a.ts",
			content: "function f(path, buffer) {\n  const socket = new WebSocket(path);\n  socket.send(\"x\");\n  const events = new EventSource(path);\n}\n",
		},
		{
			name:    "S12 cast then closed",
			path:    "a.js",
			content: "import fs from \"node:fs\";\nfunction f(path, buffer) {\n  const handle = /** @type {number} */ (fs.openSync(path));\n  fs.closeSync(handle);\n}\n",
		},
		{
			name:    "S13 project openSync",
			path:    "a.ts",
			content: "import { openSync } from \"./store\";\nfunction f(path, buffer) {\n  const handle = openSync(path);\n}\n",
		},
		{
			name:    "S15 project module named fs",
			path:    "a.js",
			content: "const fs = require(\"./fs\");\nfunction f(path, buffer) {\n  const handle = fs.openSync(path);\n}\n",
		},
		{
			name:    "declared Deno",
			path:    "a.ts",
			content: "const Deno = fake();\nasync function f(path) {\n  const handle = await Deno.open(path);\n}\n",
		},
		{
			name:    "imported Deno",
			path:    "a.ts",
			content: "import { Deno } from \"./fake\";\nasync function f(path) {\n  const handle = await Deno.open(path);\n}\n",
		},
	})
}
