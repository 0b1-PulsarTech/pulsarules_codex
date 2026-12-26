package calls

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func collect(t *testing.T, text string) Facts {
	t.Helper()

	root := tsparse.Parse(text, core.ScriptKindTS)
	if got := tsparse.FirstError(root, text); got != "" {
		t.Fatalf("parse: %s", got)
	}
	return Collect(root, text)
}

func TestCollectCalls(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Call
	}{
		{
			name: "global receiver and integer argument",
			text: "process.exit(2);\n",
			want: []syntax.Call{{
				Line: 1, EndLine: 1, Name: "exit", Receiver: "process", IsStatement: true,
				Args: []syntax.Arg{{Text: "2", Int: 2, HasInt: true, Millis: 2, HasMillis: true}},
			}},
		},
		{
			name: "namespace, named and default imports",
			text: "import * as grpc from '@grpc/grpc-js';\nimport { status as st } from '@grpc/grpc-js';\n" +
				"import fs from 'node:fs';\ngrpc.credentials.create();\nst.cancel();\nfs.readFileSync(path);\n",
			want: []syntax.Call{
				{
					Line: 4, EndLine: 4, Package: "@grpc/grpc-js", Name: "credentials.create",
					Receiver: "grpc.credentials", IsStatement: true, Local: "grpc",
				},
				{
					Line:        5,
					EndLine:     5,
					Package:     "@grpc/grpc-js",
					Name:        "status.cancel",
					Receiver:    "st",
					Local:       "st",
					IsStatement: true,
				},
				{
					Line:        6,
					EndLine:     6,
					Package:     "node:fs",
					Name:        "readFileSync",
					Receiver:    "fs",
					Local:       "fs",
					IsStatement: true,
					Args: []syntax.Arg{
						{Text: "path", Ident: "path", Idents: []string{"path"}},
					},
				},
			},
		},
		{
			name: "assignment targets and spans",
			text: "const log = make();\nlet other;\nother = build(\n  1,\n);\nrun();\n",
			want: []syntax.Call{
				{Line: 1, EndLine: 1, Name: "make", Assign: "log"},
				{
					Line: 3, EndLine: 5, Name: "build", Assign: "other",
					Args: []syntax.Arg{
						{Text: "1", Int: 1, HasInt: true, Millis: 1, HasMillis: true},
					},
				},
				{Line: 6, EndLine: 6, Name: "run", IsStatement: true},
			},
		},
		{
			name: "string and negative literals",
			text: "probe('a b', -(3), \"c\");\n",
			want: []syntax.Call{{
				Line: 1, EndLine: 1, Name: "probe", IsStatement: true,
				Args: []syntax.Arg{
					{
						Text: "'a b'", Str: "a b", HasStr: true,
						Lead: "a b", Trail: "a b", IsText: true,
					},
					{Text: "-(3)", Int: -3, HasInt: true},
					{
						Text: "\"c\"", Str: "c", HasStr: true,
						Lead: "c", Trail: "c", IsText: true,
					},
				},
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := collect(t, testCase.text).Calls; !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("calls\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectArgNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		arg  string
		want []string
	}{
		{name: "identifier", arg: "token", want: []string{"token"}},
		{name: "import alias is not a candidate", arg: "fs", want: nil},
		{name: "property keeps the member", arg: "cfg.apiKey", want: []string{"apiKey"}},
		{
			name: "binary, index and non-null",
			arg:  "'a' + tokens[0] + pw!",
			want: []string{"tokens", "pw"},
		},
		{
			name: "template spans",
			arg:  "`v=${secret} ${cfg.token}`",
			want: []string{"secret", "token"},
		},
		{name: "string conversion folds", arg: "String(password)", want: []string{"password"}},
		{name: "prefix and parenthesis", arg: "-(token)", want: []string{"token"}},
		{name: "as expression", arg: "(token as string)", want: []string{"token"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := collect(t, "import fs from 'node:fs';\nprobe("+testCase.arg+");\n").Calls
			probe := got[slices.IndexFunc(got, func(call syntax.Call) bool { return call.Name == "probe" })]
			if len(probe.Args) != 1 || !reflect.DeepEqual(probe.Args[0].Idents, testCase.want) {
				t.Fatalf("probe %+v, want idents %q", probe.Args, testCase.want)
			}
		})
	}
}

func TestCollectDirectCallArgument(t *testing.T) {
	t.Parallel()

	args := collect(t, "probe(mk(x), (mk(y)), mk(z)[0], String(w));\n").Calls[0].Args
	if len(args[0].Inner) != 1 || args[0].Inner[0].Name != "mk" {
		t.Fatalf("direct call arg Inner = %+v", args[0].Inner)
	}
	for _, arg := range args[1:] {
		if len(arg.Inner) != 0 {
			t.Fatalf("non-direct arg carries Inner: %+v", arg)
		}
	}
}

func TestCollectRefs(t *testing.T) {
	t.Parallel()

	got := collect(
		t,
		"import * as grpc from '@grpc/grpc-js';\nimport { status } from '@grpc/grpc-js';\n"+
			"check(grpc.status.UNKNOWN);\nif (x === status.UNKNOWN) {}\nconst code = status.UNKNOWN;\n"+
			"function run() { return status.UNKNOWN; }\nconst o = { code: status.UNKNOWN };\n"+
			"const list = [status.UNKNOWN];\n",
	).Refs
	want := []syntax.Ref{
		{Line: 3, Package: "@grpc/grpc-js", Name: "status.UNKNOWN", Produced: true},
		{Line: 5, Package: "@grpc/grpc-js", Name: "status.UNKNOWN", Produced: true},
		{Line: 6, Package: "@grpc/grpc-js", Name: "status.UNKNOWN", Produced: true},
		{Line: 7, Package: "@grpc/grpc-js", Name: "status.UNKNOWN", Produced: true},
		{Line: 8, Package: "@grpc/grpc-js", Name: "status.UNKNOWN", Produced: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("refs\n got %+v\nwant %+v", got, want)
	}
}

func TestCollectDebuggerStatement(t *testing.T) {
	t.Parallel()

	got := collect(t, "function run() {\n  debugger;\n  debug();\n}\n").Calls
	want := []syntax.Call{
		{Line: 2, EndLine: 2, Name: "debugger", IsStatement: true},
		{Line: 3, EndLine: 3, Name: "debug", IsStatement: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %+v, want %+v", got, want)
	}
}
