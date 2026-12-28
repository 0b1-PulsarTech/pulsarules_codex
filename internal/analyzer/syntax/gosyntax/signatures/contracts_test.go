package signatures

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestContracts(t *testing.T) {
	t.Parallel()

	const source = "package pkg\n\ntype Port interface {\n\tfmt.Stringer\n\tSend(\n\t\tin map[string]any,\n" +
		"\t) error\n}\n\ntype Hook func(in string)\n\nfunc run() {\n\ttype local interface{ Stop() }\n}\n"
	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []syntax.Signature{{
		Name: "Send", Owner: "Port", Line: 5, EndLine: 7,
		ParamTypes: []syntax.ParamType{{Name: "in", Type: "map[string]any"}},
		Results:    []syntax.Result{{Type: "error"}},
	}}
	if got := Contracts(cache.FileSet(), file); !reflect.DeepEqual(got, want) {
		t.Fatalf("Contracts() = %+v, want %+v", got, want)
	}
}
