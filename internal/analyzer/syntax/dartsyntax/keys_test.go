package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestHelperKeysAndChain(t *testing.T) {
	t.Parallel()
	source := "import 'package:http/http.dart' as http;\n\n" +
		"Future<void> run(Uri u) async {\n" +
		"  await http.get(u, headers: {}).timeout(const Duration(seconds: 3));\n" +
		"  await http.post(u, body: 'x', encoding: null);\n" +
		"  await http.head(u);\n" +
		"}\n"
	file := summarizeInline(t, map[string]string{"lib/keys.dart": source})["lib/keys.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	byName := map[string]syntax.Call{}
	for _, call := range file.Calls {
		byName[call.Name] = call
	}
	if got := byName["get"]; !slices.Equal(got.Keys, []string{"headers"}) ||
		!slices.Equal(got.Chain, []string{"timeout"}) {
		t.Errorf("get = %+v", got)
	}
	if got := byName["post"]; !slices.Equal(got.Keys, []string{"body", "encoding"}) ||
		got.Chain != nil {
		t.Errorf("post = %+v", got)
	}
	if got := byName["head"]; got.Keys != nil || got.Chain != nil {
		t.Errorf("head = %+v", got)
	}
}
