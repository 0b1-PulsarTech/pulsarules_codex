package dartsyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestErrorFacts(t *testing.T) {
	const errorsSource = `sealed class DomainError implements Exception {}
final class GoneError extends DomainError implements Marker {}
Never a() => throw StateError('x');
void b() {
  try {
    g();
  } on GoneError {
    rethrow;
  } on prefix.Other<int>? catch (error) {
    throwWithStackTrace(error, StackTrace.current);
  } catch (error) {
    h();
  }
  g().catchError((_) => null);
  throw const GoneError();
}
final r = (value: null, error: null);
final s = (error: null, other: 1, value: null);
final t = (value: 1, error: null);
void c() => expect(f, throwsA(isA<GoneError>()));
// throw here, throwsNothing
const hint = 'throw it } catch (e) {';
void d(error) => throw error;
void e() => throw Exception('x');
class S { set v(int x) {} int get w => 1; }
`

	t.Parallel()
	file := summarizeInline(t, map[string]string{"lib/errors.dart": errorsSource})["lib/errors.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	testCases := []struct {
		name string
		got  any
		want any
	}{
		{"setters", setterNames(file), []string{"v"}},
		{"throws", file.Throws, []syntax.Throw{
			{Line: 3, Kind: syntax.ThrowRaise, Type: "StateError", Grade: syntax.ThrowFault},
			{Line: 8, Kind: syntax.ThrowRethrow, Type: "rethrow"},
			{Line: 10, Kind: syntax.ThrowRethrow, Type: "throwWithStackTrace"},
			{Line: 15, Kind: syntax.ThrowRaise, Type: "GoneError", Grade: syntax.ThrowSpecific},
			{Line: 23, Kind: syntax.ThrowRaise},
			{Line: 24, Kind: syntax.ThrowRaise, Type: "Exception", Grade: syntax.ThrowGeneric},
		}},
		{"catches", file.Catches, []syntax.Catch{
			{Line: 7, Type: "GoneError"},
			{Line: 9, Type: "prefix.Other"},
			{Line: 11},
			{Line: 14},
		}},
		{"matchers", file.Matchers, []syntax.Matcher{{Line: 20, Name: "throwsA"}}},
		{"null results", file.NullResults, []syntax.NullResult{{Line: 17}, {Line: 18}}},
		{"classes", file.Classes, []syntax.Class{
			{Name: "DomainError", Supers: []string{"Exception"}},
			{
				Name: "GoneError", Supers: []string{"DomainError", "Marker"}, Inherits: true,
			},
			{Name: "S", Supers: []string{}},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if !reflect.DeepEqual(testCase.got, testCase.want) {
				t.Errorf("%s = %+v, want %+v", testCase.name, testCase.got, testCase.want)
			}
		})
	}
}

func setterNames(file *syntax.File) []string {
	var names []string
	for _, function := range file.Functions {
		if function.Setter {
			names = append(names, function.Name)
		}
	}
	return names
}

func TestWithoutLogic(t *testing.T) {
	t.Parallel()
	sources := map[string]string{
		"lib/port.dart":     "import 'b.dart';\n\nabstract interface class A {\n\tFuture<int> load({int page = 1});\n\tint get size;\n}\n",
		"lib/barrel.dart":   "export 'b.dart';\nexport 'c.dart' show C;\n",
		"lib/typedef.dart":  "typedef Result<Value> = ({Value? value, Object? error});\n",
		"lib/empty.dart":    "// nothing\n",
		"lib/arrow.dart":    "abstract interface class A {\n\tint size() => 1;\n}\n",
		"lib/block.dart":    "abstract class A {\n\tvoid run() {}\n}\n",
		"lib/valued.dart":   "abstract class A {\n\tfinal int size = 1;\n}\n",
		"lib/static.dart":   "abstract class A {\n\tstatic int size() => 1;\n}\n",
		"lib/concrete.dart": "class A {\n\tconst A();\n}\n",
		"lib/enum.dart":     "enum A { one }\n",
		"lib/function.dart": "int a() => 1;\n",
		"lib/factory.dart":  "abstract class A {\n\tfactory A() => B();\n}\n",
	}
	want := map[string]bool{
		"lib/port.dart": true, "lib/barrel.dart": true, "lib/typedef.dart": true,
		"lib/empty.dart": true,
	}
	files := summarizeInline(t, sources)
	for path := range sources {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			file := files[path]
			if file == nil || file.ParseError != "" {
				t.Fatalf("file = %+v", file)
			}
			if file.WithoutLogic != want[path] {
				t.Errorf("WithoutLogic = %v, want %v", file.WithoutLogic, want[path])
			}
		})
	}
}

func TestExportedDirectives(t *testing.T) {
	t.Parallel()
	source := "import 'package:a/src/x.dart';\nexport 'package:b/src/y.dart' show Y;\npart 'z.dart';\n"
	file := summarizeInline(t, map[string]string{"lib/dir.dart": source})["lib/dir.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	want := []syntax.Import{
		{Literal: "'package:b/src/y.dart'", Line: 2},
		{Literal: "'z.dart'", Line: 3},
	}
	if !reflect.DeepEqual(file.Exports, want) {
		t.Errorf("exports = %+v, want %+v", file.Exports, want)
	}
}
