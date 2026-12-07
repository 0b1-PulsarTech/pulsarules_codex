package panics

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, source string) []syntax.Throw {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func sanctioned(t *testing.T, source string) []bool {
	t.Helper()

	throws := collect(t, source)
	got := make([]bool, 0, len(throws))
	for _, thrown := range throws {
		got = append(got, thrown.Sanctioned)
	}
	return got
}

func TestCollect_Sanctioned(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []bool
	}{
		{
			"plain panic is a new failure",
			"package p\n\nfunc run() {\n\tpanic(\"x\")\n}\n",
			[]bool{false},
		},
		{
			"error value is a new failure",
			"package p\n\nfunc run(err error) {\n\tpanic(err)\n}\n",
			[]bool{false},
		},
		{
			"re-panic of a recovered value",
			"package p\n\nfunc run() {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tpanic(r)\n\t\t}\n\t}()\n}\n",
			[]bool{true},
		},
		{
			"recovered by assignment",
			"package p\n\nfunc run() {\n\tdefer func() {\n\t\tvar r any\n\t\tr = recover()\n\t\tpanic(r)\n\t}()\n}\n",
			[]bool{true},
		},
		{
			"panic of recover itself",
			"package p\n\nfunc run() {\n\tpanic(recover())\n}\n",
			[]bool{true},
		},
		{
			"a recovered value handed in as any",
			"package p\n\nfunc rePanic(recovered any) {\n\tpanic(recovered)\n}\n",
			[]bool{true},
		},
		{
			"a string parameter is a message, not a recovered value",
			"package p\n\nfunc fail(message string) {\n\tpanic(message)\n}\n",
			[]bool{false},
		},
		{
			"the net/http abort sentinel",
			"package p\n\nfunc abort() {\n\tpanic(http.ErrAbortHandler)\n}\n",
			[]bool{true},
		},
		{
			"another http selector is not the sentinel",
			"package p\n\nfunc abort() {\n\tpanic(http.ErrBodyNotAllowed)\n}\n",
			[]bool{false},
		},
		{
			"Must function and method",
			"package p\n\nfunc MustParse() {\n\tpanic(\"x\")\n}\n\ntype B struct{}\n\nfunc (B) MustBuild() {\n\tpanic(\"y\")\n}\n",
			[]bool{true, true},
		},
		{
			"closure inside a Must function",
			"package p\n\nfunc MustRun() {\n\tgo func() {\n\t\tpanic(\"x\")\n\t}()\n}\n",
			[]bool{true},
		},
		{
			"names that only start with the letters",
			"package p\n\nfunc Mustard() {\n\tpanic(\"x\")\n}\n\nfunc mustParse() {\n\tpanic(\"y\")\n}\n",
			[]bool{false, false},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := sanctioned(t, testCase.source); !slices.Equal(got, testCase.want) {
				t.Fatalf("sanctioned = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_KindAndLine(t *testing.T) {
	t.Parallel()

	got := collect(t, "package p\n\nfunc run() {\n\tx.panic(1)\n\tpanic(2)\n}\n")
	want := []syntax.Throw{{Line: 5, Kind: syntax.ThrowPanic, Type: "panic"}}
	if !slices.Equal(got, want) {
		t.Fatalf("throws = %+v, want %+v", got, want)
	}
}
