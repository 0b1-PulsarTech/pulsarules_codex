package typeescapes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, body string) []syntax.TypeEscape {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte("package p\n\n"+body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	untyped := func(line int, text string) syntax.TypeEscape {
		return syntax.TypeEscape{Line: line, Kind: syntax.EscapeUntyped, Text: text}
	}
	testCases := []collectCase{
		{
			name: "parameter",
			body: "func load(raw any) {}\n",
			want: []syntax.TypeEscape{untyped(3, "any")},
		},
		{
			name: "result and spelled interface",
			body: "func load() (interface{}, error) { return nil, nil }\n",
			want: []syntax.TypeEscape{untyped(3, "interface{}")},
		},
		{
			name: "struct field",
			body: "type Box struct {\n\tItems []any\n}\n",
			want: []syntax.TypeEscape{untyped(4, "any")},
		},
		{
			name: "map of any in a field",
			body: "type Box struct {\n\tAttrs map[string]any\n}\n",
			want: []syntax.TypeEscape{untyped(4, "any")},
		},
		{
			name: "interface method signature",
			body: "type Store interface {\n\tPut(key string, value any) error\n}\n",
			want: []syntax.TypeEscape{untyped(4, "any")},
		},
		{
			name: "function literal parameter",
			body: "var run = func(raw any) {}\n",
			want: []syntax.TypeEscape{untyped(3, "any")},
		},
		{
			name: "variadic",
			body: "func log(args ...any) {}\n",
			want: []syntax.TypeEscape{untyped(3, "any")},
		},
		{name: "generic constraint is not an escape", body: "func keys[T any](items []T) {}\n"},
		{name: "generic type constraint", body: "type Set[T any] struct{ items []T }\n"},
		{
			name: "any inside a body is a raw edge",
			body: "func load() {\n\tvar raw any\n\t_ = []any{raw}\n}\n",
		},
		{
			name: "type switch and assertion are not signatures",
			body: "func kind(v error) {\n\t_ = v.(interface{ Unwrap() error })\n}\n",
		},
		{
			name: "interface with methods is typed",
			body: "func use(v interface{ Close() error }) {}\n",
		},
		{name: "constraint union", body: "type Number interface{ ~int | ~float64 }\n"},
	}
	runCases(t, testCases)
}

func runCases(t *testing.T, testCases []collectCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.body); !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

type collectCase struct {
	name string
	body string
	want []syntax.TypeEscape
}

func TestCollect_Dictated(t *testing.T) {
	t.Parallel()

	untyped := syntax.TypeEscape{Line: 3, Kind: syntax.EscapeUntyped, Text: "any"}
	runCases(t, []collectCase{
		{
			name: "variadic forwarded to a variadic callee",
			body: "func warn(msg string, args ...any) {\n\tlog.Warn(msg, args...)\n}\n",
		},
		{
			name: "variadic not forwarded",
			body: "func warn(msg string, args ...any) {\n\tlog.Warn(msg, args)\n}\n",
			want: []syntax.TypeEscape{untyped},
		},
		{
			name: "type argument of an instantiation",
			body: "func serve(end Endpoint[any, None]) {}\n",
		},
		{
			name: "method of a type asserted to an interface",
			body: "var _ Binder = (*reader)(nil)\n\nfunc (rdr reader) Bind(v any) error { return nil }\n",
		},
		{
			name: "method of an unasserted type",
			body: "func (rdr reader) Bind(v any) error { return nil }\n",
			want: []syntax.TypeEscape{untyped},
		},
	})
}

func TestCollect_PassThrough(t *testing.T) {
	t.Parallel()

	untyped := syntax.TypeEscape{Line: 3, Kind: syntax.EscapeUntyped, Text: "any"}
	testCases := []collectCase{
		{
			name: "parameter only forwarded to a call",
			body: "func hash(body any) ([]byte, error) {\n\treturn json.Marshal(body)\n}\n",
		},
		{
			name: "parameter also read",
			body: "func hash(body any) {\n\t_ = body.(string)\n\tuse(body)\n}\n",
			want: []syntax.TypeEscape{untyped},
		},
		{
			name: "parameter never used",
			body: "func hash(body any) {}\n",
			want: []syntax.TypeEscape{untyped},
		},
		{
			name: "map parameter is not a pass-through",
			body: "func hash(body map[string]any) {\n\tuse(body)\n}\n",
			want: []syntax.TypeEscape{untyped},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.body); !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
