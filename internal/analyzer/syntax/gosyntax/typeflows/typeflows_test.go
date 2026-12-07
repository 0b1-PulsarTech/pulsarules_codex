package typeflows

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/shapes"
)

const localPkg = "example.test/acme/svc/orders"

func local(name string) syntax.TypeRef { return syntax.TypeRef{Package: localPkg, Name: name} }

func lib(name string) syntax.TypeRef {
	return syntax.TypeRef{Package: "example.test/acme/lib", Name: name}
}

func collect(t *testing.T, body string) []syntax.TypeFlow {
	t.Helper()

	cache := astcache.New()
	src := "package p\n\nimport \"example.test/acme/lib\"\n\n" + body
	file, err := cache.Parse("pkg.go", []byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file, shapes.NewQualifier(file, localPkg))
}

type flowKey struct {
	Func string
	Line int
	Port bool
}

func equalFlows(got, want []syntax.TypeFlow) bool {
	return slices.EqualFunc(got, want, func(left, right syntax.TypeFlow) bool {
		leftKey := flowKey{left.Func, left.Line, left.Port}
		rightKey := flowKey{right.Func, right.Line, right.Port}
		return leftKey == rightKey && slices.Equal(left.Inputs, right.Inputs) &&
			slices.Equal(left.Outputs, right.Outputs) && slices.Equal(left.Builds, right.Builds)
	})
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []flowCase{
		{name: "no declarations", body: "var x int\n"},
		{
			name: "params and results",
			body: "func Convert(row lib.Row, n int) (Local, error) { return Local{}, nil }\n",
			want: []syntax.TypeFlow{{
				Func: "Convert", Line: 5, Inputs: []syntax.TypeRef{lib("Row")},
				Outputs: []syntax.TypeRef{local("Local")}, Builds: []syntax.TypeRef{local("Local")},
			}},
		},
		{
			name: "receiver is an input",
			body: "func (svc *Service) Load(id ID) lib.Out { return lib.Out{} }\n",
			want: []syntax.TypeFlow{
				{
					Func:    "Service.Load",
					Line:    5,
					Inputs:  []syntax.TypeRef{local("Service"), local("ID")},
					Outputs: []syntax.TypeRef{lib("Out")},
					Builds:  []syntax.TypeRef{lib("Out")},
				},
			},
		},
		{
			name: "generic receiver and function parameters are not refs",
			body: "func (box Box[T]) Get(key K) T { var zero T; return zero }\n",
			want: []syntax.TypeFlow{{
				Func: "Box.Get", Line: 5, Inputs: []syntax.TypeRef{local("Box"), local("K")},
			}},
		},
	}
	runCases(t, testCases)
}

func TestCollect_BuildsAndPorts(t *testing.T) {
	t.Parallel()

	testCases := []flowCase{
		{
			name: "pointer slice and elided composite literals",
			body: "func Build() []*lib.Item {\n\titem := &lib.Item{}\n" +
				"\treturn []*lib.Item{item, {}}\n}\n",
			want: []syntax.TypeFlow{{
				Func: "Build", Line: 5, Outputs: []syntax.TypeRef{lib("Item")},
				Builds: []syntax.TypeRef{lib("Item")},
			}},
		},
		{
			name: "literal inside a closure",
			body: "func Run() {\n\tdo(func() { _ = Local{} })\n}\n",
			want: []syntax.TypeFlow{{
				Func: "Run", Line: 5, Builds: []syntax.TypeRef{local("Local")},
			}},
		},
		{
			name: "bodyless declaration",
			body: "func External(in lib.In) lib.Out\n",
			want: []syntax.TypeFlow{{
				Func: "External", Line: 5, Inputs: []syntax.TypeRef{lib("In")},
				Outputs: []syntax.TypeRef{lib("Out")},
			}},
		},
		{
			name: "interface methods are ports",
			body: "type Store interface {\n\tio.Closer\n\tSave(in Local) (lib.Out, error)\n\tPing()\n}\n",
			want: []syntax.TypeFlow{
				{
					Func: "Store.Save", Line: 7, Port: true,
					Inputs: []syntax.TypeRef{local("Local")}, Outputs: []syntax.TypeRef{lib("Out")},
				},
				{Func: "Store.Ping", Line: 8, Port: true},
			},
		},
	}
	runCases(t, testCases)
}

type flowCase struct {
	name string
	body string
	want []syntax.TypeFlow
}

func runCases(t *testing.T, testCases []flowCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.body)
			if !equalFlows(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
