package dartsyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestContracts(t *testing.T) {
	t.Parallel()

	const source = `abstract interface class Port {
  Future<void> send(
    Map<String, dynamic> row,
  );
  void run() {}
  external void native();
}
mixin Loader {
  String load();
}
abstract class Child extends Port {
  @override
  Future<void> send(Map<String, dynamic> row);
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	want := []syntax.Signature{
		{
			Name: "send", Owner: "Port", Line: 2, EndLine: 4, Returns: "Future<void>",
			ParamTypes: []syntax.ParamType{{Name: "row", Type: "Map<String, dynamic>"}},
		},
		{
			Name: "load", Owner: "Loader", Line: 9, EndLine: 9, Returns: "String",
			ParamTypes: []syntax.ParamType{},
		},
	}
	if !reflect.DeepEqual(file.Contracts, want) {
		t.Fatalf("Contracts = %+v, want %+v", file.Contracts, want)
	}
	if len(file.Signatures) != 0 {
		t.Fatalf("Signatures = %+v, want none", file.Signatures)
	}
}
