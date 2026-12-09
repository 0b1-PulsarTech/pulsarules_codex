package dartsyntax

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func describeLoops(loops []syntax.UnorderedLoop) []string {
	var out []string
	for _, loop := range loops {
		for _, app := range loop.Appends {
			out = append(out, fmt.Sprintf("%d %s %s %s sorted=%t leak=%s",
				loop.Line, loop.Ranged, loop.Container, app.Target, app.Sorted, app.Leak))
		}
	}
	return out
}

const head = "import 'dart:collection';\n\n"

func loopOver(ranged, tail string) string {
	return head + "List<String> f(HashSet<String> items, HashMap<String, int> table) {\n" +
		"  final out = <String>[];\n  for (final item in " + ranged + ") {\n    out.add(item);\n  }\n" +
		tail + "}\n"
}

func TestHelperUnorderedLoops(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "hash set annotation returned",
			source: loopOver("items", "  return out;\n"),
			want:   []string{"5 items hash-set out sorted=false leak=return"},
		},
		{
			name:   "hash map keys",
			source: loopOver("table.keys", "  return out;\n"),
			want:   []string{"5 table.keys hash-map out sorted=false leak=return"},
		},
		{
			name:   "hash map entries",
			source: loopOver("table.entries", "  return out;\n"),
			want:   []string{"5 table.entries hash-map out sorted=false leak=return"},
		},
		{
			name:   "hash set construction",
			source: loopOver("HashSet<String>.from(items)", "  return out;\n"),
			want:   []string{"5 HashSet<String>.from(items) hash-set out sorted=false leak=return"},
		},
		{
			name:   "cascade sort before the return",
			source: loopOver("items", "  out..sort();\n  return out;\n"),
			want:   []string{"5 items hash-set out sorted=true leak=return"},
		},
		{
			name:   "method sort before the return",
			source: loopOver("items", "  out.sort();\n  return out;\n"),
			want:   []string{"5 items hash-set out sorted=true leak=return"},
		},
		{
			name:   "sort after the leak does not count",
			source: loopOver("items", "  print(out);\n  out.sort();\n  return out;\n"),
			want:   []string{"5 items hash-set out sorted=false leak=write"},
		},
		{
			name:   "joined",
			source: loopOver("items", "  return [out.join(',')];\n"),
			want:   []string{"5 items hash-set out sorted=false leak=join"},
		},
	}
	runLoopCases(t, testCases)
}

func TestHelperUnorderedLoops_Receivers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "linked set is ordered",
			source: loopOver("LinkedHashSet<String>.from(items)", "  return out;\n"),
		},
		{
			name: "plain set parameter is ordered",
			source: head + "List<String> f(Set<String> items) {\n  final out = <String>[];\n" +
				"  for (final item in items) {\n    out.add(item);\n  }\n  return out;\n}\n",
		},
		{
			name: "local hash set",
			source: head + "List<String> f(List<String> rows) {\n  final seen = HashSet<String>();\n" +
				"  final out = <String>[];\n  for (final item in seen) {\n    out.add(item);\n  }\n" +
				"  return out;\n}\n",
			want: []string{"6 seen hash-set out sorted=false leak=return"},
		},
		{
			name: "building a set is order insensitive",
			source: head + "Set<String> f(HashSet<String> items) {\n  final out = <String>{};\n" +
				"  for (final item in items) {\n    out.add(item);\n  }\n  return out;\n}\n",
		},
		{
			name: "hash set field",
			source: head + "class Bag {\n  Bag(this.names);\n  final HashSet<String> names;\n" +
				"  List<String> list() {\n    final out = <String>[];\n" +
				"    for (final name in this.names) {\n      out.add(name);\n    }\n" +
				"    return out;\n  }\n}\n",
			want: []string{"8 this.names hash-set out sorted=false leak=return"},
		},
		{
			name: "local rebound to a list",
			source: head + "List<String> f(List<String> rows) {\n  var seen = HashSet<String>();\n" +
				"  seen = rows.toSet().toList();\n  final out = <String>[];\n" +
				"  for (final item in seen) {\n    out.add(item);\n  }\n  return out;\n}\n",
		},
		{
			name: "add then break keeps one element",
			source: head + "List<String> f(HashSet<String> items) {\n  final out = <String>[];\n" +
				"  for (final item in items) {\n    out.add(item);\n    break;\n  }\n" +
				"  return out;\n}\n",
		},
	}
	runLoopCases(t, testCases)
}

func runLoopCases(t *testing.T, testCases []struct {
	name   string
	source string
	want   []string
},
) {
	t.Helper()

	sources := make(map[string]string, len(testCases))
	for idx, testCase := range testCases {
		sources[fmt.Sprintf("lib/case_%02d.dart", idx)] = testCase.source
	}
	files := summarizeInline(t, sources)
	for idx, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := fmt.Sprintf("lib/case_%02d.dart", idx)
			got := describeLoops(files[path].UnorderedLoops)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
