package calls

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, content string) Facts {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(content))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func TestCollectCalls(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Call
	}{
		{
			name: "package call carries the import path and line span",
			body: "package p\n\nimport \"time\"\n\nfunc run() {\n\ttime.Sleep(5 *\n\t\ttime.Second)\n}\n",
			want: []syntax.Call{
				{
					Line: 6, EndLine: 7, Package: "time", Name: "Sleep", Receiver: "time",
					Args: []syntax.Arg{{
						Text: "5 * time.Second", Idents: []string{"Second"},
						Millis: 5000, Unit: 1000, HasMillis: true,
					}},
				},
			},
		},
		{
			name: "aliased import and shadowed import",
			body: "package p\n\nimport clk \"time\"\n\nfunc run(clk fake) {\n\tclk.Sleep(1)\n}\n\nfunc other() {\n\tclk.Sleep(1)\n}\n",
			want: []syntax.Call{
				{
					Line: 6, EndLine: 6, Name: "Sleep", Receiver: "clk",
					Args: []syntax.Arg{{Text: "1", Int: 1, HasInt: true}},
				},
				{
					Line: 10, EndLine: 10, Package: "time", Name: "Sleep", Receiver: "clk",
					Args: []syntax.Arg{{Text: "1", Int: 1, HasInt: true}},
				},
			},
		},
		{
			name: "receiver chain and assignment target",
			body: "package p\n\nfunc run() {\n\tlg := mk()\n\tsrv.log.Info(\"x\")\n\tmk().Info(\"y\")\n}\n",
			want: []syntax.Call{
				{Line: 4, EndLine: 4, Name: "mk", Assign: "lg"},
				{
					Line: 5, EndLine: 5, Name: "Info", Receiver: "srv.log",
					Args: []syntax.Arg{{Text: "\"x\"", Str: "x", HasStr: true}},
				},
				{
					Line: 6, EndLine: 6, Name: "Info", Via: "mk.Info",
					Args: []syntax.Arg{{Text: "\"y\"", Str: "y", HasStr: true}},
				},
				{Line: 6, EndLine: 6, Name: "mk"},
			},
		},
		{
			name: "signed integer literal argument",
			body: "package p\n\nimport \"os\"\n\nfunc run() {\n\tos.Exit(-(3))\n\tos.Exit(0x10)\n\tos.Exit(code)\n}\n",
			want: []syntax.Call{
				{
					Line: 6, EndLine: 6, Package: "os", Name: "Exit", Receiver: "os",
					Args: []syntax.Arg{{Text: "-(3)", Int: -3, HasInt: true}},
				},
				{
					Line: 7, EndLine: 7, Package: "os", Name: "Exit", Receiver: "os",
					Args: []syntax.Arg{{Text: "0x10", Int: 16, HasInt: true}},
				},
				{
					Line: 8, EndLine: 8, Package: "os", Name: "Exit", Receiver: "os",
					Args: []syntax.Arg{{Text: "code", Ident: "code", Idents: []string{"code"}}},
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := collect(t, testCase.body).Calls; !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("calls\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectArgNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want syntax.Arg
	}{
		{
			name: "identifier",
			body: "tok",
			want: syntax.Arg{Text: "tok", Ident: "tok", Idents: []string{"tok"}},
		},
		{
			name: "import name is not a candidate",
			body: "os",
			want: syntax.Arg{Text: "os", Ident: "os"},
		},
		{
			name: "selector keeps only the member",
			body: "cfg.Token",
			want: syntax.Arg{Text: "cfg.Token", Idents: []string{"Token"}},
		},
		{
			name: "wrappers descend",
			body: "*(&tok)",
			want: syntax.Arg{Text: "*(&tok)", Idents: []string{"tok"}},
		},
		{
			name: "binary keeps both sides",
			body: "left + right[0]",
			want: syntax.Arg{Text: "left + right[0]", Idents: []string{"left", "right"}},
		},
		{
			name: "conversion folds its operand",
			body: "string(secret)",
			want: syntax.Arg{Text: "string(secret)", Idents: []string{"secret"}},
		},
		{
			name: "byte slice conversion folds",
			body: "[]byte(secret)",
			want: syntax.Arg{Text: "[]byte(secret)", Idents: []string{"secret"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			body := "package p\n\nimport \"os\"\n\nfunc run() {\n\tprobe(" + testCase.body + ")\n}\n"
			got := collect(t, body).Calls
			var probe syntax.Call
			for _, call := range got {
				if call.Name == "probe" {
					probe = call
				}
			}
			if len(probe.Args) != 1 || !reflect.DeepEqual(probe.Args[0], testCase.want) {
				t.Fatalf("arg\n got %+v\nwant %+v", probe.Args, testCase.want)
			}
		})
	}
}

func TestCollectDirectCallArgument(t *testing.T) {
	t.Parallel()

	got := collect(t, "package p\n\nfunc run() {\n\tprobe(mk(x), (mk(y)), mk(z)[0])\n}\n").Calls
	args := got[0].Args
	if len(args[0].Inner) != 1 || args[0].Inner[0].Name != "mk" {
		t.Fatalf("direct call arg Inner = %+v", args[0].Inner)
	}
	if len(args[1].Inner) != 0 || len(args[2].Inner) != 0 {
		t.Fatalf("wrapped call args carry Inner: %+v %+v", args[1].Inner, args[2].Inner)
	}
}

func TestCollectRefsAndFields(t *testing.T) {
	t.Parallel()

	body := "package p\n\nimport (\n\t\"time\"\n\t\"google.golang.org/grpc/codes\"\n)\n\n" +
		"type clock struct {\n\tnow, later func() time.Time\n\tskew func() int\n\tat func(int) time.Time\n}\n\n" +
		"func run() codes.Code {\n\tcheck(codes.Unknown)\n\tif x == codes.Unknown {\n\t}\n\treturn (codes.Unknown)\n}\n"
	got := collect(t, body)
	wantRefs := []syntax.Ref{
		{Line: 4, Package: "time"},
		{Line: 5, Package: "google.golang.org/grpc/codes"},
		{Line: 15, Package: "google.golang.org/grpc/codes", Name: "Unknown", Produced: true},
		{Line: 18, Package: "google.golang.org/grpc/codes", Name: "Unknown", Produced: true},
	}
	if !reflect.DeepEqual(got.Refs, wantRefs) {
		t.Fatalf("refs\n got %+v\nwant %+v", got.Refs, wantRefs)
	}
	wantFields := []syntax.Field{
		{Name: "now", Line: 9, Type: "func() time.Time"},
		{Name: "skew", Line: 10, Type: "func() int"},
	}
	if !reflect.DeepEqual(got.Fields, wantFields) {
		t.Fatalf("fields\n got %+v\nwant %+v", got.Fields, wantFields)
	}
}

func TestCollectDotImports(t *testing.T) {
	t.Parallel()

	body := "package p\n\nimport (\n\t. \"time\"\n\t. \"example.test/codes\"\n)\n\n" +
		"func run() {\n\tSleep(1)\n\tcheck(Unknown)\n\tlocal()\n}\n\nfunc local() {}\n"
	got := collect(t, body)
	calls := make([]string, 0, len(got.Calls))
	for _, call := range got.Calls {
		calls = append(calls, call.Package+"|"+call.Name)
	}
	wantCalls := []string{
		"|Sleep", "time|Sleep", "example.test/codes|Sleep",
		"|check", "time|check", "example.test/codes|check", "|local",
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("calls\n got %q\nwant %q", calls, wantCalls)
	}
	wantRefs := []syntax.Ref{
		{Line: 4, Package: "time"},
		{Line: 5, Package: "example.test/codes"},
		{Line: 10, Package: "time", Name: "Unknown", Produced: true},
		{Line: 10, Package: "example.test/codes", Name: "Unknown", Produced: true},
	}
	if !reflect.DeepEqual(got.Refs, wantRefs) {
		t.Fatalf("refs\n got %+v\nwant %+v", got.Refs, wantRefs)
	}
}
