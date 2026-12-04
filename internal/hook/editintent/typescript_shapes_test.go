package editintent

import "testing"

func TestDetect_TypeScriptArrowConsts(t *testing.T) {
	t.Parallel()

	const arrow = "export const load = "
	testCases := []detectCase{
		{
			name:   "arrow rename",
			before: arrow + "(id: string): number => id.length;\n",
			after:  "export const fetch = (id: string): number => id.length;\n",
			want:   tsChange(Rename, "load", "fetch"),
		},
		{
			name:   "arrow required param added",
			before: arrow + "(id: string): number => id.length;\n",
			after:  arrow + "(id: string, key: string): number => id.length;\n",
			want: tsChange(
				Signature, "load(id: string): number", "load(id: string, key: string): number",
			),
		},
		{
			name:   "async arrow return type changed",
			before: arrow + "async (id: string): Promise<number> => 1;\n",
			after:  arrow + "async (id: string): Promise<string> => 1;\n",
			want: tsChange(
				Signature, "load(id: string): Promise<number>", "load(id: string): Promise<string>",
			),
		},
		{
			name:   "arrow optional param added",
			before: arrow + "(id: string): number => 1;\n",
			after:  arrow + "(id: string, force?: boolean): number => 1;\n",
		},
		{
			name:   "arrow defaulted param added",
			before: arrow + "(id: string): number => 1;\n",
			after:  arrow + "(id: string, n: number = 3): number => 1;\n",
		},
		{
			name:   "arrow param renamed",
			before: arrow + "(id: string): number => 1;\n",
			after:  arrow + "(key: string): number => 1;\n",
		},
		{
			name:   "arrow body edit only",
			before: arrow + "(id: string): number => 1;\n",
			after:  arrow + "(id: string): number => 2;\n",
		},
		{
			name:   "arrow swapped for a different one",
			before: arrow + "(id: string): number => id.length;\n",
			after:  "export const other = (key: number): string => String(key);\n",
		},
		{
			name:   "non-exported arrow signature",
			before: "const load = (id: string) => 1;\n",
			after:  "const load = (id: string, key: string) => 1;\n",
		},
		{
			name:   "parenthesised constant rename",
			before: "export const LIMIT = (1 + 2) * 3;\n",
			after:  "export const MAX = (1 + 2) * 3;\n",
			want:   tsChange(Rename, "LIMIT", "MAX"),
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptTypes(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "type alias rename",
			before: "export type Id = { value: string };\n",
			after:  "export type Key = { value: string };\n",
			want:   tsChange(Rename, "Id", "Key"),
		},
		{
			name:   "interface rename",
			before: "export interface Store {\n  size: number;\n}\n",
			after:  "export interface Repo {\n  size: number;\n}\n",
			want:   tsChange(Rename, "Store", "Repo"),
		},
		{
			name:   "generic interface rename",
			before: "export interface Store<T> {\n  item: T;\n}\n",
			after:  "export interface Repo<T> {\n  item: T;\n}\n",
			want:   tsChange(Rename, "Store", "Repo"),
		},
		{
			name:   "interface added",
			before: "export interface Store {\n  size: number;\n}\n",
			after:  "export interface Store {\n  size: number;\n}\nexport interface Repo {\n  name: string;\n}\n",
		},
		{
			name:   "interface deleted",
			before: "export interface Store {\n  size: number;\n}\nexport type Id = string;\n",
			after:  "export type Id = string;\n",
		},
		{
			name:   "interface member edit",
			before: "export interface Store {\n  size: number;\n}\n",
			after:  "export interface Store {\n  size: number;\n  name: string;\n}\n",
		},
		{
			name:   "type swapped for a different one",
			before: "export type Id = { value: string };\n",
			after:  "export type Count = number;\n",
		},
		{
			name:   "type only re-export",
			before: "export type { Id } from './id';\n",
			after:  "export type { Key } from './key';\n",
		},
		{
			name:   "default exported interface renamed",
			before: "export default interface Store {\n  size: number;\n}\n",
			after:  "export default interface Repo {\n  size: number;\n}\n",
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptReexports(t *testing.T) {
	t.Parallel()

	testCases := []detectCase{
		{
			name:   "alias renamed",
			before: "export { a as b };\n",
			after:  "export { a as c };\n",
			want:   tsChange(Rename, "b", "c"),
		},
		{
			name:   "alias added to a plain export",
			before: "export { a };\n",
			after:  "export { a as b };\n",
			want:   tsChange(Rename, "a", "b"),
		},
		{
			name:   "renamed from a module",
			before: "export { a as b } from './m';\n",
			after:  "export { a as c } from './m';\n",
			want:   tsChange(Rename, "b", "c"),
		},
		{
			name:   "renamed inside a multi-line list",
			before: "export {\n  one,\n  a as b,\n};\n",
			after:  "export {\n  one,\n  a as c,\n};\n",
			want:   tsChange(Rename, "b", "c"),
		},
		{
			name:   "one specifier swapped for another",
			before: "export { a, b } from './m';\n",
			after:  "export { a, c } from './m';\n",
		},
		{
			name:   "specifier added",
			before: "export { a };\n",
			after:  "export { a, b };\n",
		},
		{
			name:   "specifier deleted",
			before: "export { a, b };\n",
			after:  "export { a };\n",
		},
		{
			name:   "default alias renamed",
			before: "export { a as default };\n",
			after:  "export { a as main };\n",
		},
		{
			name:   "default source re-exported under a new name",
			before: "export { default as Old } from './m';\n",
			after:  "export { default as New } from './m';\n",
		},
		{
			name:   "star re-export edited",
			before: "export * from './a';\n",
			after:  "export * from './b';\n",
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_TypeScriptOverloads(t *testing.T) {
	t.Parallel()

	const impl = "export function f(a: any): any {\n  return a;\n}\n"
	const stringOverload = "export function f(a: string): string;\n"
	const numberOverload = "export function f(a: number): number;\n"
	const booleanOverload = "export function f(a: boolean): boolean;\n"
	testCases := []detectCase{
		{
			name:   "overload removed",
			before: stringOverload + numberOverload + booleanOverload + impl,
			after:  stringOverload + numberOverload + impl,
			want: tsChange(
				Signature,
				"f(a: boolean): boolean",
				"f(a: string): string | f(a: number): number",
			),
		},
		{
			name:   "overload param type changed",
			before: stringOverload + numberOverload + impl,
			after:  stringOverload + "export function f(a: bigint): number;\n" + impl,
			want: tsChange(
				Signature,
				"f(a: number): number",
				"f(a: string): string | f(a: bigint): number",
			),
		},
		{
			name:   "overload added",
			before: stringOverload + numberOverload + impl,
			after:  stringOverload + numberOverload + booleanOverload + impl,
		},
		{
			name:   "overload param renamed",
			before: stringOverload + numberOverload + impl,
			after:  "export function f(key: string): string;\n" + numberOverload + impl,
		},
		{
			name:   "overload optional param added",
			before: stringOverload + numberOverload + impl,
			after:  "export function f(a: string, n?: number): string;\n" + numberOverload + impl,
		},
		{
			name:   "implementation body edit",
			before: stringOverload + numberOverload + impl,
			after:  stringOverload + numberOverload + "export function f(a: any): any {\n  return 1;\n}\n",
		},
		{
			name:   "single function gains overloads",
			before: "export function f(a: string): string {\n  return a;\n}\n",
			after:  numberOverload + stringOverload + "export function f(a: any): any {\n  return a;\n}\n",
		},
	}
	runDetect(t, "/work/acme/a.ts", testCases)
}

func TestDetect_SvelteScripts(t *testing.T) {
	t.Parallel()

	const tail = "</script>\n<p>hi</p>\n"
	svelteChange := func(kind Kind, oldName, newName string) []Change {
		return []Change{{Kind: kind, Lang: "svelte", Old: oldName, New: newName}}
	}
	testCases := []detectCase{
		{
			name:   "plain script rename",
			before: "<script>\n  export function load(id) {\n    return id;\n  }\n" + tail,
			after:  "<script>\n  export function fetch(id) {\n    return id;\n  }\n" + tail,
			want:   svelteChange(Rename, "load", "fetch"),
		},
		{
			name:   "plain script signature",
			before: "<script>\n  export function load(id) {\n    return id;\n  }\n" + tail,
			after:  "<script>\n  export function load(id, key) {\n    return id;\n  }\n" + tail,
			want:   svelteChange(Signature, "load(id)", "load(id, key)"),
		},
		{
			name:   "plain script optional param added",
			before: "<script>\n  export function load(id) {\n    return id;\n  }\n" + tail,
			after:  "<script>\n  export function load(id, key = 1) {\n    return id;\n  }\n" + tail,
		},
		{
			name:   "plain script non-exported rename",
			before: "<script>\n  function load(id) {\n    return id;\n  }\n" + tail,
			after:  "<script>\n  function fetch(id) {\n    return id;\n  }\n" + tail,
		},
	}
	runDetect(t, "/work/acme/a.svelte", testCases)
}
