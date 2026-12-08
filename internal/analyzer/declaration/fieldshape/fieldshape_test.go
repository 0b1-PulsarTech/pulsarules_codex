package fieldshape

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type shapeProvider struct {
	shapes map[string][]syntax.Shape
	flows  map[string][]syntax.TypeFlow
	lang   language.ID
}

func (provider shapeProvider) Languages() []language.ID {
	return []language.ID{cmp.Or(provider.lang, language.Go)}
}

func (provider shapeProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	out := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		out[src.Path] = &syntax.File{
			Path: src.Path, Language: cmp.Or(provider.lang, language.Go),
			Caps:   syntax.CapShapes | syntax.CapTypeFlows,
			Shapes: provider.shapes[src.Path], PackagePath: path.Dir(src.Path),
			TypeFlows: provider.flows[src.Path],
		}
	}
	return out, nil
}

type scenario struct {
	lang    language.ID
	shapes  map[string][]syntax.Shape
	flows   map[string][]syntax.TypeFlow
	files   map[string]string
	changed []string
	params  pass.ParamSet
}

func field(name, typ string) syntax.ShapeField {
	kind := syntax.TypeKind("")
	if strings.HasPrefix(typ, "func(") {
		kind = syntax.KindFunc
	}
	return syntax.ShapeField{Name: name, Type: typ, Line: 1, Bool: typ == "bool", Kind: kind}
}

func fields(names ...string) []syntax.ShapeField {
	out := make([]syntax.ShapeField, 0, len(names))
	for _, name := range names {
		out = append(out, field(name, "string"))
	}
	return out
}

func shapeAt(name string, line int, list []syntax.ShapeField) syntax.Shape {
	return syntax.Shape{
		Name:    name,
		Line:    line,
		EndLine: line + len(list) + 1,
		Kind:    syntax.ShapeStruct,
		Fields:  list,
	}
}

func one(path string, shape syntax.Shape) scenario {
	return scenario{shapes: map[string][]syntax.Shape{path: {shape}}}
}

func run(t *testing.T, scene scenario) []string {
	t.Helper()

	found := analyze(t, scene)
	got := make([]string, 0, len(found))
	for _, item := range found {
		got = append(got, fmt.Sprintf("%s:%d:%s", item.File, item.Line, item.Message))
	}
	slices.Sort(got)
	return got
}

func analyze(t *testing.T, scene scenario) []finding.Finding {
	t.Helper()

	mapFS := fstest.MapFS{}
	sources := make([]syntax.Source, 0, len(scene.shapes))
	var changed []pass.FileChange
	for path := range scene.shapes {
		content := scene.files[path]
		if content == "" {
			content = "package acme\n"
		}
		mapFS[path] = &fstest.MapFile{Data: []byte(content)}
		sources = append(sources, syntax.Source{Path: path, Content: []byte(content)})
		if len(scene.changed) == 0 || slices.Contains(scene.changed, path) {
			changed = append(changed, pass.FileChange{Path: path, Extension: ".go"})
		}
	}
	for path, content := range scene.files {
		mapFS[path] = &fstest.MapFile{Data: []byte(content)}
	}
	provider := source.NewFSProvider(mapFS, "", source.SkipSet{})
	cache := syntax.NewCache(
		[]syntax.Provider{
			shapeProvider{shapes: scene.shapes, flows: scene.flows, lang: scene.lang},
		},
		syntax.Corpus{Sources: sources, Read: provider.Read, Module: func() string { return "" }},
	)
	ctx := &pass.Context{
		Syntax: cache, ChangedFiles: changed, TestClassifier: testfile.Defaults(),
		Sources: provider,
	}
	if scene.params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: scene.params},
		}}
	}
	return NewAnalyzer().Analyze(ctx)
}

func assertFindings(t *testing.T, scene scenario, want []string) {
	t.Helper()

	want = slices.Sorted(slices.Values(want))
	if got := run(t, scene); !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
}

func TestAnalyze_RuleA(t *testing.T) {
	t.Parallel()

	closed := fields("ID", "ClosedAt", "ClosedBy", "ClosedDispositionCodeID")
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"group of three",
			one("acme/conv.go", shapeAt("Conversation", 11, closed)),
			[]string{
				"acme/conv.go:11:ClosedAt, ClosedBy, ClosedDispositionCodeID share the prefix Closed",
			},
		},
		{
			"longest shared word run",
			one("acme/msg.go", shapeAt("Thread", 3,
				fields("ID", "LastMessageAt", "LastMessageBy", "LastMessageText"))),
			[]string{
				"acme/msg.go:3:LastMessageAt, LastMessageBy, LastMessageText share the prefix LastMessage",
			},
		},
		{
			"group is the whole struct", one("acme/a.go", shapeAt("Closure", 3,
				fields("ClosedAt", "ClosedBy", "ClosedReason"))), nil,
		},
		{
			"two fields are not a group", one("acme/a.go", shapeAt("Thing", 3,
				fields("ID", "ClosedAt", "ClosedBy"))), nil,
		},
		{
			"single word fields are in no group", one("acme/a.go", shapeAt("Thing", 3,
				fields("Closed", "Open", "Done", "Name"))), nil,
		},
		{
			"embedded fields never count", one("acme/a.go", shapeAt("Thing", 3, []syntax.ShapeField{
				field("ID", "string"), field("ClosedAt", "string"), field("ClosedBy", "string"),
				{Name: "ClosedBase", Type: "Base", Embedded: true},
			})), nil,
		},
		{
			"all bool group", one("acme/a.go", shapeAt("Flags", 3, []syntax.ShapeField{
				field("ID", "string"), field("IsOpen", "bool"), field("IsDone", "bool"),
				field("IsSent", "bool"),
			})), nil,
		},
		{
			"mixed predicate group is kept",
			one("acme/a.go", shapeAt("Flags", 3, []syntax.ShapeField{
				field("ID", "string"), field("IsOpen", "bool"), field("IsDone", "bool"),
				field("IsLabel", "string"),
			})),
			[]string{"acme/a.go:3:IsOpen, IsDone, IsLabel share the prefix Is"},
		},
		{
			"want and got prefixes", one("acme/a.go", shapeAt("row", 3,
				fields("ID", "WantA", "WantB", "WantC", "GotA", "GotB", "GotC"))), nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_Exclusions(t *testing.T) {
	t.Parallel()

	closed := fields("ID", "ClosedAt", "ClosedBy", "ClosedReason")
	wire := shapeAt("Payload", 3, closed)
	wire.Wire = true
	generated := one("acme/gen.go", shapeAt("Thing", 3, closed))
	generated.files = map[string]string{
		"acme/gen.go": "// Code generated by acme. DO NOT EDIT.\npackage acme\n",
	}
	message := "ClosedAt, ClosedBy, ClosedReason share the prefix Closed"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"generated file", generated, nil},
		{"test file", one("acme/thing_test.go", shapeAt("Thing", 3, closed)), nil},
		{"testdata dir", one("acme/testdata/thing.go", shapeAt("Thing", 3, closed)), nil},
		{"fixtures dir", one("acme/fixtures/thing.go", shapeAt("Thing", 3, closed)), nil},
		{"vendor dir", one("vendor/acme/thing.go", shapeAt("Thing", 3, closed)), nil},
		{"test support dir", one("acme/genfixtures/thing.go", shapeAt("Thing", 3, closed)), nil},
		{
			"test_support replaced",
			scenario{
				shapes: map[string][]syntax.Shape{
					"acme/genfixtures/thing.go": {shapeAt("Thing", 3, closed)},
				},
				params: pass.ParamSet{pass.ParamTestSupport: []string{"**/other/**"}},
			},
			[]string{"acme/genfixtures/thing.go:3:" + message},
		},
		{"wire shape", one("acme/wire.go", wire), nil},
		{
			"wire shape with wire_types",
			scenario{
				shapes: map[string][]syntax.Shape{"acme/wire.go": {wire}},
				params: pass.ParamSet{paramWireTypes: true},
			},
			[]string{"acme/wire.go:3:" + message},
		},
		{
			"ignore_prefixes replaces the default", scenario{
				shapes: map[string][]syntax.Shape{"acme/a.go": {shapeAt("Thing", 3, closed)}},
				params: pass.ParamSet{paramIgnorePrefixes: []string{"closed"}},
			}, nil,
		},
		{
			"min_group lowered",
			scenario{
				shapes: map[string][]syntax.Shape{"acme/a.go": {shapeAt("Thing", 3,
					fields("ID", "OpenedAt", "OpenedBy"))}},
				params: pass.ParamSet{paramMinGroup: 2},
			},
			[]string{"acme/a.go:3:OpenedAt, OpenedBy share the prefix Opened"},
		},
		{
			"min_group raised", scenario{
				shapes: map[string][]syntax.Shape{"acme/a.go": {shapeAt("Thing", 3, closed)}},
				params: pass.ParamSet{paramMinGroup: 4},
			}, nil,
		},
		{
			"unchanged file is not reported", scenario{
				shapes: map[string][]syntax.Shape{
					"acme/a.go": {shapeAt("Thing", 3, closed)}, "acme/b.go": {},
				},
				changed: []string{"acme/b.go"},
			}, nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_SkipsLanguagesOutsideDescribe(t *testing.T) {
	t.Parallel()

	closed := fields("ID", "ClosedAt", "ClosedBy", "ClosedDispositionCodeID")
	testCases := []struct {
		name  string
		lang  language.ID
		path  string
		count int
	}{
		{"go is judged", language.Go, "acme/conv.go", 1},
		{"dart is judged", language.Dart, "lib/conv.dart", 1},
		{"typescript is judged", language.TypeScript, "src/conv.ts", 1},
		{"rust is skipped", language.Rust, "src/conv.rs", 0},
		{"java is skipped", language.Java, "src/Conv.java", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scene := one(testCase.path, shapeAt("Conversation", 11, closed))
			scene.lang = testCase.lang
			if got := run(t, scene); len(got) != testCase.count {
				t.Fatalf("findings = %q, want %d", got, testCase.count)
			}
		})
	}
}
