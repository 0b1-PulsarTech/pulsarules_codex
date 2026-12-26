package calls

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, lines ...string) Facts {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func TestCollectCalls(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Call
	}{
		{
			name:  "module function through plain import",
			lines: []string{"import time", "time.sleep(2)"},
			want: []syntax.Call{
				{
					Line:        2,
					EndLine:     2,
					Package:     "time",
					Name:        "sleep",
					Receiver:    "time",
					Local:       "time",
					IsStatement: true,
					Args: []syntax.Arg{
						{Text: "2", Int: 2, HasInt: true, Millis: 2000, HasMillis: true},
					},
				},
			},
		},
		{
			name:  "aliased import and dotted module",
			lines: []string{"import os.path as osp", "import a.b", "osp.join(x)", "a.b.run()"},
			want: []syntax.Call{
				{
					Line:        3,
					EndLine:     3,
					Package:     "os.path",
					Name:        "join",
					Receiver:    "osp",
					Local:       "osp",
					IsStatement: true,
					Args:        []syntax.Arg{{Text: "x", Ident: "x", Idents: []string{"x"}}},
				},
				{
					Line:        4,
					EndLine:     4,
					Package:     "a.b",
					Name:        "run",
					Receiver:    "a.b",
					Local:       "a",
					IsStatement: true,
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := collect(t, testCase.lines...).Calls; !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("calls\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectBoundCalls(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Call
	}{
		{
			name: "from import binds a member",
			lines: []string{
				"from time import sleep as nap",
				"from sys import exit",
				"nap(1)",
				"exit(-3)",
			},
			want: []syntax.Call{
				{
					Line: 3, EndLine: 3, Package: "time", Name: "sleep", IsStatement: true,
					Local: "nap",
					Args: []syntax.Arg{
						{Text: "1", Int: 1, HasInt: true, Millis: 1000, HasMillis: true},
					},
				},
				{
					Line: 4, EndLine: 4, Package: "sys", Name: "exit", IsStatement: true,
					Local: "exit",
					Args:  []syntax.Arg{{Text: "-3", Int: -3, HasInt: true}},
				},
			},
		},
		{
			name:  "receiver chain, assignment target and unresolved call",
			lines: []string{"log = make()", "self.logger.info('x')", "run()"},
			want: []syntax.Call{
				{Line: 1, EndLine: 1, Name: "make", Assign: "log"},
				{
					Line: 2, EndLine: 2, Name: "info", Receiver: "self.logger", IsStatement: true,
					Args: []syntax.Arg{{
						Text: "'x'", Str: "x", HasStr: true,
						Lead: "x", Trail: "x", IsText: true,
					}},
				},
				{Line: 3, EndLine: 3, Name: "run", IsStatement: true},
			},
		},
		{
			name:  "call spanning lines",
			lines: []string{"print(", "    1,", ")"},
			want: []syntax.Call{{
				Line: 1, EndLine: 3, Name: "print", IsStatement: true,
				Args: []syntax.Arg{
					{Text: "1", Int: 1, HasInt: true, Millis: 1000, HasMillis: true},
				},
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := collect(t, testCase.lines...).Calls; !reflect.DeepEqual(got, testCase.want) {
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
		{name: "module alias is not a candidate", arg: "os", want: nil},
		{name: "attribute keeps the member", arg: "cfg.api_key", want: []string{"api_key"}},
		{name: "binary and subscript", arg: "'a' + tokens[0] + pw", want: []string{"tokens", "pw"}},
		{
			name: "f-string interpolation",
			arg:  "f'v={secret} {cfg.token!r}'",
			want: []string{"secret", "token"},
		},
		{name: "str conversion folds", arg: "str(password)", want: []string{"password"}},
		{name: "unary and parenthesis", arg: "-(token)", want: []string{"token"}},
		{name: "percent format", arg: "'%s' % token", want: []string{"token"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := collect(t, "import os", "probe("+testCase.arg+")").Calls
			probe := got[slices.IndexFunc(got, func(call syntax.Call) bool { return call.Name == "probe" })]
			if len(probe.Args) != 1 {
				t.Fatalf("probe = %+v", probe)
			}
			if !reflect.DeepEqual(probe.Args[0].Idents, testCase.want) {
				t.Fatalf("idents %q, want %q", probe.Args[0].Idents, testCase.want)
			}
		})
	}
}

func TestCollectDirectCallArgument(t *testing.T) {
	t.Parallel()

	got := collect(t, "probe(mk(x), (mk(y)), mk(z)[0], str(w))").Calls
	args := got[0].Args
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
		"import grpc",
		"from grpc import StatusCode as Code",
		"check(grpc.StatusCode.UNKNOWN)",
		"if x == grpc.StatusCode.UNKNOWN:",
		"    pass",
		"return_value = Code.UNKNOWN",
		"def run():",
		"    return grpc.StatusCode.UNKNOWN",
		"call(code=Code.UNKNOWN)",
	).Refs
	want := []syntax.Ref{
		{Line: 3, Package: "grpc", Name: "StatusCode.UNKNOWN", Produced: true},
		{Line: 6, Package: "grpc", Name: "StatusCode.UNKNOWN", Produced: true},
		{Line: 8, Package: "grpc", Name: "StatusCode.UNKNOWN", Produced: true},
		{Line: 9, Package: "grpc", Name: "StatusCode.UNKNOWN", Produced: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("refs\n got %+v\nwant %+v", got, want)
	}
}

func TestCollectCallStatementAndMember(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Call
	}{
		{
			name:  "statement call has no handle",
			lines: []string{"run()"},
			want:  []syntax.Call{{Line: 1, EndLine: 1, Name: "run", IsStatement: true}},
		},
		{
			name:  "attribute assignment is a member target",
			lines: []string{"self.timer = make()"},
			want:  []syntax.Call{{Line: 1, EndLine: 1, Name: "make", Member: "self.timer"}},
		},
		{
			name:  "argument position is neither",
			lines: []string{"keep(make())"},
			want: []syntax.Call{
				{
					Line:        1,
					EndLine:     1,
					Name:        "keep",
					IsStatement: true,
					Args: []syntax.Arg{
						{Text: "make()", Inner: []syntax.Call{{Line: 1, EndLine: 1, Name: "make"}}},
					},
				},
				{Line: 1, EndLine: 1, Name: "make"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := collect(t, testCase.lines...).Calls; !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("calls\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectCallDaemon(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  bool
	}{
		{name: "keyword", lines: []string{"worker = Thread(target=run, daemon=True)"}, want: true},
		{
			name: "attribute set after",
			lines: []string{
				"def go():",
				"    worker = Thread(target=run)",
				"    worker.daemon = True",
			},
			want: true,
		},
		{
			name: "member attribute set after",
			lines: []string{
				"def go(self):",
				"    self.t = Timer(5, run)",
				"    self.t.daemon = True",
			},
			want: true,
		},
		{
			name: "setDaemon call after",
			lines: []string{
				"def go():",
				"    worker = Thread(target=run)",
				"    worker.setDaemon(True)",
			},
			want: true,
		},
		{
			name: "setDaemon false",
			lines: []string{
				"def go():",
				"    worker = Thread(target=run)",
				"    worker.setDaemon(False)",
			},
		},
		{name: "keyword false", lines: []string{"worker = Thread(target=run, daemon=False)"}},
		{name: "other thread", lines: []string{"a = Thread(run)", "b.daemon = True"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			calls := collect(t, testCase.lines...).Calls
			if len(calls) == 0 || calls[0].IsDaemon != testCase.want {
				t.Fatalf("calls = %+v, want IsDaemon %v", calls, testCase.want)
			}
		})
	}
}
