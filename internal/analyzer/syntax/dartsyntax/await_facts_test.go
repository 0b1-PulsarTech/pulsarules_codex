package dartsyntax

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestHelperAwaitFacts(t *testing.T) {
	t.Parallel()

	const source = `Future<void> save() async {}
Future<int>? load() => null;
Stream<int> ticks() async* {}
void run(List<int> items) {
  save();
  unawaited(save());
  save().ignore();
  final one = save();
  items..add(1);
}
class Repo extends Base {
  void save() {}
}
class Plain {
  Future<void> keep() async {}
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	type fact struct {
		Name, Class     string
		Async, TopLevel bool
	}
	functions := make([]fact, 0, len(file.Functions))
	for _, fn := range file.Functions {
		functions = append(functions, fact{
			Name: fn.Name, Class: fn.Class, Async: fn.Async, TopLevel: fn.TopLevel,
		})
	}
	wantFunctions := []fact{
		{Name: "save", Async: true, TopLevel: true},
		{Name: "load", Async: true, TopLevel: true},
		{Name: "ticks", TopLevel: true},
		{Name: "run", TopLevel: true},
		{Name: "save", Class: "Repo"},
		{Name: "keep", Class: "Plain", Async: true},
	}
	if !slices.Equal(functions, wantFunctions) {
		t.Errorf("functions = %+v, want %+v", functions, wantFunctions)
	}
	var statements []string
	for _, call := range file.Calls {
		if call.IsStatement {
			statements = append(statements, call.Receiver+"."+call.Name)
		}
	}
	wantStatements := []string{".save", ".unawaited", "save().ignore"}
	if !slices.Equal(statements, wantStatements) {
		t.Errorf("statements = %q, want %q", statements, wantStatements)
	}
	wantClasses := []syntax.Class{
		{Name: "Repo", Supers: []string{"Base"}, Inherits: true},
		{Name: "Plain"},
	}
	got := make([]syntax.Class, 0, len(file.Classes))
	for _, class := range file.Classes {
		if len(class.Supers) == 0 {
			class.Supers = nil
		}
		got = append(got, class)
	}
	if !slices.EqualFunc(got, wantClasses, func(left, right syntax.Class) bool {
		return left.Name == right.Name && left.Inherits == right.Inherits &&
			slices.Equal(left.Supers, right.Supers)
	}) {
		t.Errorf("classes = %+v, want %+v", got, wantClasses)
	}
}

func TestHelperAwaitFacts_Void(t *testing.T) {
	t.Parallel()

	const source = `void keep() async {}
Future<void> save() async {}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	got := make([]bool, 0, len(file.Functions))
	for _, fn := range file.Functions {
		got = append(got, fn.Async)
	}
	if want := []bool{false, true}; !slices.Equal(got, want) {
		t.Fatalf("async = %v, want %v", got, want)
	}
}

func TestHelperAwaitFacts_Imports(t *testing.T) {
	t.Parallel()

	const source = `import 'a.dart' show one, two;
import 'b.dart' hide three;
import 'c.dart' as repo;
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	got := make([]string, 0, len(file.Imports))
	for _, imported := range file.Imports {
		got = append(got, fmt.Sprintf("%q %q %q", imported.Show, imported.Hide, imported.Prefix))
	}
	want := []string{`"one two" "" ""`, `"" "three" ""`, `"" "" "repo"`}
	if !slices.Equal(got, want) {
		t.Fatalf("imports = %q, want %q", got, want)
	}
}

func TestHelperAwaitFacts_Prefix(t *testing.T) {
	t.Parallel()

	const source = `import 'b.dart' as repo;
void run() {
  repo.save();
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	got := make([]string, 0, len(file.Calls))
	for _, call := range file.Calls {
		got = append(got, call.Local+"."+call.Name)
	}
	if want := []string{"repo.save"}; !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}
