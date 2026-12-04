package dartsyntax

import (
	"slices"
	"testing"
)

func TestSummarizeInterfaceNames(t *testing.T) {
	t.Parallel()
	const source = `abstract interface class Store {
  int load(String id);
}
abstract class Base {}
class Impl implements Store {
  int load(String id) => 1;
}
interface class Open {}
mixin Mixed {}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	var got []string
	for _, name := range file.Names {
		if name.Interface {
			got = append(got, name.Name)
		}
	}
	want := []string{"Store"}
	if !slices.Equal(got, want) {
		t.Fatalf("interfaces %q, want %q", got, want)
	}
}
