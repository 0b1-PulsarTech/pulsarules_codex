package identifier

import "testing"

func TestCheckAcronymDictated(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/acronym", []ruleCase{
		{
			name: "typescript awaited result returned as shorthand", path: "src/a.ts",
			source: "async function f(c: C) { const messageId = await c.send(); " +
				"return { messageId }; }",
		},
		{
			name: "typescript destructured object fields", path: "src/a.ts",
			source: "function f(r: R) { const { chatId, voter } = r; use(chatId, voter); }",
		},
		{
			name: "typescript destructured parameter", path: "src/a.ts",
			source: "function f({ chatId }: P) { use(chatId); }",
		},
		{
			name: "typescript parameter returned as shorthand", path: "src/a.ts",
			source: "function f(chatId: string) { return { chatId }; }",
		},
		{
			name: "typescript nested object binding with default", path: "src/a.ts",
			source: "function f(r: R) { const { inner: { chatId = \"\" } } = r; use(chatId); }",
		},
		{
			name: "typescript shorthand inside a nested block", path: "src/a.ts",
			source: "function f(m: M) { const chatId = m.to; if (m.ok) { " +
				"send({ ...m, chatId }); } }",
		},
		{
			name: "typescript array bindings returned as shorthand", path: "src/a.ts",
			source: "const [socket, sessionId] = argv; run({ socket, sessionId });",
		},
		{
			name: "javascript awaited result returned as shorthand", path: "src/a.js",
			source: "async function f(c) { const messageId = await c.send(); " +
				"return { messageId }; }",
		},
		{
			name: "svelte destructured fields", path: "src/lib/Card.svelte",
			source: "<script lang=\"ts\">const { chatId } = data; use(chatId);</script>",
		},
		{
			name: "typescript plain parameter", path: "src/a.ts",
			source: "function isDirect(chatId: string) { return chatId.length > 0; }",
			want:   []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "typescript renamed binding", path: "src/a.ts",
			source: "function f(r: R) { const { id: chatId } = r; use(chatId); }",
			want:   []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "typescript array binding", path: "src/a.ts",
			source: "function f(r: R) { const [chatId] = r; use(chatId); }",
			want:   []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "typescript function declaration", path: "src/a.ts",
			source: "export function toChatId(v: string) { return v; }",
			want:   []string{acronymHit("1", "toChatId", "toChatID")},
		},
		{
			name: "typescript type alias", path: "src/a.ts",
			source: "type HttpClient = { a: number };",
			want:   []string{acronymHit("1", "HttpClient", "HTTPClient")},
		},
		{
			name: "typescript arrow assigned name returned as shorthand", path: "src/a.ts",
			source: "const parseUrl = (v: string) => v; export const api = { parseUrl };",
			want:   []string{acronymHit("1", "parseUrl", "parseURL")},
		},
		{
			name: "typescript same name in another function", path: "src/a.ts",
			source: "function a() { const chatId = x(); use(chatId); } " +
				"function b(chatId: string) { return { chatId }; }",
			want: []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "typescript named property is not shorthand", path: "src/a.ts",
			source: "function f() { const chatId = x(); use({ key: chatId }); }",
			want:   []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "typescript shorthand of an inner parameter", path: "src/a.ts",
			source: "function f() { const chatId = x(); " +
				"return items.map((chatId) => ({ chatId })); }",
			want: []string{acronymHit("1", "chatId", "chatID")},
		},
		{
			name: "svelte props binding", path: "src/lib/Card.svelte",
			source: "<script lang=\"ts\">let { userId }: Props = $props();</script>",
			want:   []string{acronymHit("1", "userId", "userID")},
		},
	})
}

func TestCheckDictatedBindingKeepsNoise(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{{
		name: "svelte destructured noise stays reported", path: "src/a.ts",
		source: "const { info } = r;",
		want:   []string{`1 name "info" contains a noise word`},
	}})
}
