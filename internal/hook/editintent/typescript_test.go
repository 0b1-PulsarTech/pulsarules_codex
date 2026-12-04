package editintent

import "testing"

func tsChange(kind Kind, oldName, newName string) []Change {
	return []Change{{Kind: kind, Lang: "typescript", Old: oldName, New: newName}}
}

func TestDetect_TypeScriptRenames(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "exported function rename",
			before: "export function load(id: string): number {\n  return id.length;\n}\n",
			after:  "export function fetch(id: string): number {\n  return id.length;\n}\n",
			want:   tsChange(Rename, "load", "fetch"),
		},
		{
			name:   "exported async function rename",
			before: "export async function load(id: string) {\n  return id;\n}\n",
			after:  "export async function fetch(id: string) {\n  return id;\n}\n",
			want:   tsChange(Rename, "load", "fetch"),
		},
		{
			name:   "exported class rename",
			before: "export class Store {\n  size = 1;\n}\n",
			after:  "export class Repo {\n  size = 1;\n}\n",
			want:   tsChange(Rename, "Store", "Repo"),
		},
		{
			name:   "exported const rename",
			before: "export const LIMIT = 10;\n",
			after:  "export const MAX = 10;\n",
			want:   tsChange(Rename, "LIMIT", "MAX"),
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptExtensions(t *testing.T) {
	t.Parallel()

	for _, ext := range []string{".tsx", ".mts", ".cts"} {
		testCases := []detectCase{{
			name:   "rename in " + ext,
			before: "export function load(id) {\n  return id;\n}\n",
			after:  "export function fetch(id) {\n  return id;\n}\n",
			want:   []Change{{Kind: Rename, Lang: "typescript", Old: "load", New: "fetch"}},
		}}
		runDetect(t, "/work/acme/a"+ext, testCases)
	}
}

func TestDetect_TypeScriptSignatures(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "param added",
			before: "export function load(id: string): number {\n  return 1;\n}\n",
			after:  "export function load(id: string, force: boolean): number {\n  return 1;\n}\n",
			want: tsChange(
				Signature, "load(id: string): number", "load(id: string, force: boolean): number",
			),
		},
		{
			name:   "return type changed",
			before: "export function load(id: string): number {\n  return 1;\n}\n",
			after:  "export function load(id: string): string {\n  return '1';\n}\n",
			want:   tsChange(Signature, "load(id: string): number", "load(id: string): string"),
		},
		{
			name:   "param removed across lines",
			before: "export function load(\n  id: string,\n  force: boolean,\n) {\n  return id;\n}\n",
			after:  "export function load(\n  id: string,\n) {\n  return id;\n}\n",
			want:   tsChange(Signature, "load(id: string, force: boolean)", "load(id: string)"),
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptNeither(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "local rename inside an exported function",
			before: "export function load(id: string) {\n  function helper() {\n    return id;\n  }\n  return helper();\n}\n",
			after:  "export function load(id: string) {\n  function assist() {\n    return id;\n  }\n  return assist();\n}\n",
		},
		{
			name:   "non-exported function rename",
			before: "function load(id: string) {\n  return id;\n}\n",
			after:  "function fetch(id: string) {\n  return id;\n}\n",
		},
		{
			name:   "non-exported signature change",
			before: "function load(id: string) {\n  return id;\n}\n",
			after:  "function load(id: string, force: boolean) {\n  return id;\n}\n",
		},
		{
			name:   "comment edit",
			before: "// loads one\nexport function load(id: string) {\n  return id;\n}\n",
			after:  "// fetches one\n/* export function gone(a) {} */\nexport function load(id: string) {\n  return id;\n}\n",
		},
		{
			name:   "import reorder",
			before: "import { a } from './a';\nimport { b } from './b';\nexport const LIMIT = 10;\n",
			after:  "import { b } from './b';\nimport { a } from './a';\nexport const LIMIT = 10;\n",
		},
		{
			name:   "body edit only",
			before: "export function load(id: string) {\n  return id;\n}\n",
			after:  "export function load(id: string) {\n  return id + '!';\n}\n",
		},
		{
			name:   "export text inside a string",
			before: "const note = 'export function a(x) {}';\n",
			after:  "const note = 'export function b(x) {}';\n",
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_Svelte(t *testing.T) {
	t.Parallel()

	const head = "<script lang=\"ts\">\n"
	const tail = "</script>\n<p>hi</p>\n"
	svelteChange := func(kind Kind, oldName, newName string) []Change {
		return []Change{{Kind: kind, Lang: "svelte", Old: oldName, New: newName}}
	}
	testCases := []detectCase{
		{
			name:   "exported function rename",
			before: head + "  export function load(id: string) {\n    return id;\n  }\n" + tail,
			after:  head + "  export function fetch(id: string) {\n    return id;\n  }\n" + tail,
			want:   svelteChange(Rename, "load", "fetch"),
		},
		{
			name:   "exported function signature",
			before: head + "  export function load(id: string) {\n    return id;\n  }\n" + tail,
			after:  head + "  export function load(id: string, n: number) {\n    return id;\n  }\n" + tail,
			want:   svelteChange(Signature, "load(id: string)", "load(id: string, n: number)"),
		},
		{
			name:   "plain javascript script is not read",
			before: "<script>\n  export function load(id) {\n    return id;\n  }\n</script>\n",
			after:  "<script>\n  export function fetch(id) {\n    return id;\n  }\n</script>\n",
		},
		{
			name:   "non-exported rename",
			before: head + "  function load(id: string) {\n    return id;\n  }\n" + tail,
			after:  head + "  function fetch(id: string) {\n    return id;\n  }\n" + tail,
		},
		{
			name:   "markup edit",
			before: head + "  export const LIMIT = 10;\n" + tail,
			after:  head + "  export const LIMIT = 10;\n</script>\n<p>bye</p>\n",
		},
	}
	runDetect(t, "/work/acme/a.svelte", testCases)
}

func TestDetect_TypeScriptCompatible(t *testing.T) {
	t.Parallel()

	const fnHead = "export function load("
	testCases := []detectCase{
		{
			name:   "param renamed",
			before: fnHead + "id: string): number {\n  return 1;\n}\n",
			after:  fnHead + "key: string): number {\n  return 1;\n}\n",
		},
		{
			name:   "default value changed",
			before: fnHead + "id: string, n = 1): number {\n  return 1;\n}\n",
			after:  fnHead + "id: string, n = 2): number {\n  return 1;\n}\n",
		},
		{
			name:   "optional param added",
			before: fnHead + "id: string): number {\n  return 1;\n}\n",
			after:  fnHead + "id: string, force?: boolean): number {\n  return 1;\n}\n",
		},
		{
			name:   "defaulted param added",
			before: fnHead + "id: string): number {\n  return 1;\n}\n",
			after:  fnHead + "id: string, n: number = 3): number {\n  return 1;\n}\n",
		},
		{
			name:   "generic constraint with parentheses",
			before: "export function map<T extends (x: number) => string>(fn: T) {\n  return fn;\n}\n",
			after:  "export function map<T extends (x: number) => string>(fn: T) {\n  return fn(1);\n}\n",
		},
		{
			name:   "const swapped for a different one",
			before: "export const LIMIT = 10;\n",
			after:  "export const TIMEOUT_MS = 5000;\n",
		},
		{
			name:   "default export function renamed",
			before: "export default function load(id: string) {\n  return id;\n}\n",
			after:  "export default function fetch(id: string) {\n  return id;\n}\n",
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptStillDenied(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "param type changed",
			before: "export function load(id: string) {\n  return 1;\n}\n",
			after:  "export function load(id: number) {\n  return 1;\n}\n",
			want:   tsChange(Signature, "load(id: string)", "load(id: number)"),
		},
		{
			name:   "optional made required",
			before: "export function load(id?: string) {\n  return 1;\n}\n",
			after:  "export function load(id: string) {\n  return 1;\n}\n",
			want:   tsChange(Signature, "load(id?: string)", "load(id: string)"),
		},
		{
			name: "required param added after a generic constraint with parentheses",
			before: "export function map<T extends (x: number) => string>(fn: T) {\n" +
				"  return fn;\n}\n",
			after: "export function map<T extends (x: number) => string>(fn: T, n: number) {\n" +
				"  return fn;\n}\n",
			want: tsChange(Signature, "map(fn: T)", "map(fn: T, n: number)"),
		},
		{
			name:   "required param added",
			before: "export function load(id: string) {\n  return 1;\n}\n",
			after:  "export function load(id: string, key: string) {\n  return 1;\n}\n",
			want:   tsChange(Signature, "load(id: string)", "load(id: string, key: string)"),
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_JavaScriptLang(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{{
		name:   "rename in javascript",
		before: "export function load(id) {\n  return id;\n}\n",
		after:  "export function fetch(id) {\n  return id;\n}\n",
		want:   []Change{{Kind: Rename, Lang: "javascript", Old: "load", New: "fetch"}},
	}}
	for _, ext := range []string{".js", ".jsx", ".mjs", ".cjs"} {
		runDetect(t, "/work/acme/a"+ext, testCases)
	}
}
