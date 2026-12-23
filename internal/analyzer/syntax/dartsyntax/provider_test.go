package dartsyntax

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(runWithSharedCache(m))
}

func runWithSharedCache(m *testing.M) int {
	cache, err := os.MkdirTemp("", "dartsyntax-cache-")
	if err != nil {
		return 1
	}
	defer func() { _ = os.RemoveAll(cache) }()
	if setErr := os.Setenv("XDG_CACHE_HOME", cache); setErr != nil {
		return 1
	}
	if _, lookErr := exec.LookPath("dart"); lookErr == nil {
		_, _ = New().helper.Exe(context.Background())
	}
	return m.Run()
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("testdata", "integration", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func TestProviderLanguages(t *testing.T) {
	t.Parallel()
	got := New().Languages()
	if len(got) != 1 || got[0] != language.Dart {
		t.Errorf("Languages() = %v, want [dart]", got)
	}
}

func TestSummarizeWithoutDart(t *testing.T) {
	testCases := []struct {
		name    string
		sources []syntax.Source
		wantErr string
	}{
		{name: "no sources needs no dart"},
		{
			name:    "missing dart names the step",
			sources: []syntax.Source{{Path: "lib/a.dart", Content: []byte("void main() {}")}},
			wantErr: "locate dart",
		},
		{
			name:    "missing dart mentions fvm",
			sources: []syntax.Source{{Path: "lib/a.dart", Content: []byte("void main() {}")}},
			wantErr: "fvm users need one",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			files, err := New().Summarize(
				context.Background(), syntax.Corpus{Sources: testCase.sources},
			)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("error = %v, want containing %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil || len(files) != 0 {
				t.Errorf("Summarize = %v, %v", files, err)
			}
		})
	}
}

func summarizeInline(t *testing.T, contents map[string]string) map[string]*syntax.File {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	skipWhereXDGIsIgnored(t)
	sources := make([]syntax.Source, 0, len(contents))
	for path := range contents {
		if !strings.HasSuffix(path, ".dart") {
			continue
		}
		sources = append(sources, syntax.Source{
			Path: path, IsTest: strings.HasSuffix(path, "_test.dart"),
			Content: []byte(contents[path]),
		})
	}
	read := func(path string) ([]byte, bool) {
		content, isFound := contents[path]
		return []byte(content), isFound
	}
	files, err := New().Summarize(
		context.Background(), syntax.Corpus{Sources: sources, Read: read},
	)
	if err != nil {
		for _, unusable := range []string{"dart pub get", "Dart SDK 3.11+ required"} {
			if strings.Contains(err.Error(), unusable) {
				t.Skipf("dart helper cannot be built here: %v", err)
			}
		}
		t.Fatalf("Summarize: %v", err)
	}
	return files
}

func functionNamed(t *testing.T, file *syntax.File, name string) syntax.Function {
	t.Helper()
	for _, function := range file.Functions {
		if function.Name == name {
			return function
		}
	}
	t.Fatalf("no function %q in %+v", name, file.Functions)
	return syntax.Function{}
}

func TestSummarizeIntegration(t *testing.T) {
	t.Parallel()
	files := summarizeInline(t, map[string]string{
		"lib/service.dart":       fixture(t, "service.dart"),
		"lib/flow.dart":          fixture(t, "flow.dart"),
		"test/service_test.dart": fixture(t, "service_test.dart"),
	})
	testCases := []struct {
		name  string
		path  string
		check func(*testing.T, *syntax.File)
	}{
		{"signatures", "lib/service.dart", checkSignatures},
		{"members and closures", "lib/service.dart", checkMembers},
		{"imports and docs", "lib/service.dart", checkImportsAndDocs},
		{"complexity", "lib/flow.dart", checkComplexity},
		{"blocks and names", "lib/flow.dart", checkBlocksAndNames},
		{"test containers", "test/service_test.dart", checkTestContainers},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file := files[testCase.path]
			if file == nil || file.ParseError != "" {
				t.Fatalf("file = %+v", file)
			}
			testCase.check(t, file)
		})
	}
}

type signatureShape struct {
	kind                             syntax.FunctionKind
	params, line, bodyStart, bodyEnd int
}

type paramShape struct {
	params, bodyEnd int
}

type flowShape struct {
	complexity, params, line, bodyEnd int
}

func checkSignatures(t *testing.T, file *syntax.File) {
	t.Helper()
	add := functionNamed(t, file, "add")
	gotAdd := signatureShape{
		kind: add.Kind, params: add.Params,
		line: add.Line, bodyStart: add.BodyStart, bodyEnd: add.BodyEnd,
	}
	wantAdd := signatureShape{
		kind:      syntax.FuncFunction,
		params:    2,
		line:      6,
		bodyStart: 6,
		bodyEnd:   6,
	}
	if gotAdd != wantAdd {
		t.Errorf("add = %+v, want %+v", gotAdd, wantAdd)
	}
	configure := functionNamed(t, file, "configure")
	gotConfigure := paramShape{params: configure.Params, bodyEnd: configure.BodyEnd}
	wantConfigure := paramShape{params: 1, bodyEnd: 8}
	if gotConfigure != wantConfigure {
		t.Errorf("configure = %+v, want %+v", gotConfigure, wantConfigure)
	}
}

func checkMembers(t *testing.T, file *syntax.File) {
	t.Helper()
	want := map[string]struct {
		kind   syntax.FunctionKind
		nested bool
	}{
		"run":          {syntax.FuncMethod, false},
		"Service":      {syntax.FuncConstructor, false},
		"Service.make": {syntax.FuncConstructor, false},
		"doubled":      {syntax.FuncAccessor, false},
		"callback":     {syntax.FuncClosure, false},
		"closure":      {syntax.FuncClosure, true},
	}
	for name, expected := range want {
		function := functionNamed(t, file, name)
		if function.Kind != expected.kind || function.Nested != expected.nested {
			t.Errorf("%s = %+v, want %+v", name, function, expected)
		}
	}
	for _, function := range file.Functions {
		if function.Name == "Service.named" {
			t.Errorf("bodiless constructor reported: %+v", function)
		}
	}
}

func checkImportsAndDocs(t *testing.T, file *syntax.File) {
	t.Helper()
	groups := []int{2, 1, 0}
	if len(file.Imports) != 3 {
		t.Fatalf("imports = %+v", file.Imports)
	}
	for index, want := range groups {
		if file.Imports[index].Group != want || file.Imports[index].Line != index+1 {
			t.Errorf("import %d = %+v, want group %d", index, file.Imports[index], want)
		}
	}
	if file.Imports[1].Literal != "'package:foo/foo.dart'" {
		t.Errorf("literal = %q", file.Imports[1].Literal)
	}
	if strings.Join(file.ImportGroups, ",") != "dart:,package:,relative" {
		t.Errorf("import groups = %v", file.ImportGroups)
	}
	want := syntax.DocSite{Symbol: "add", Kind: syntax.DocFunction, Line: 5}
	if len(file.DocSites) != 1 || file.DocSites[0] != want {
		t.Errorf("doc sites = %+v, want %+v", file.DocSites, want)
	}
}

func checkComplexity(t *testing.T, file *syntax.File) {
	t.Helper()
	flow := functionNamed(t, file, "flow")
	got := flowShape{
		complexity: flow.Complexity, params: flow.Params, line: flow.Line, bodyEnd: flow.BodyEnd,
	}
	want := flowShape{complexity: 9, params: 2, line: 1, bodyEnd: 25}
	if got != want {
		t.Errorf("flow = %+v, want %+v", got, want)
	}
}

func checkBlocksAndNames(t *testing.T, file *syntax.File) {
	t.Helper()
	wantBlocks := []syntax.Block{
		{Line: 4, Depth: 1},
		{Line: 5, Depth: 2},
		{Line: 6, Depth: 3},
		{Line: 11, Depth: 1},
		{Line: 19, Depth: 1},
		{Line: 21, Depth: 1},
	}
	if len(file.Blocks) != len(wantBlocks) {
		t.Fatalf("blocks = %+v", file.Blocks)
	}
	for index, want := range wantBlocks {
		if file.Blocks[index] != want {
			t.Errorf("block %d = %+v, want %+v", index, file.Blocks[index], want)
		}
	}
	wantNames := map[string]syntax.NameKind{
		"z": syntax.NameVariable, "e": syntax.NameCatchParameter,
		"index": syntax.NameLoopVariable, "count": syntax.NameParameter,
		"flow": syntax.NameFunction,
	}
	for _, name := range file.Names {
		if kind, ok := wantNames[name.Name]; ok && name.Kind != kind {
			t.Errorf("name %s kind = %q, want %q", name.Name, name.Kind, kind)
		}
		delete(wantNames, name.Name)
	}
	if len(wantNames) != 0 {
		t.Errorf("names missing: %v", wantNames)
	}
}

func checkTestContainers(t *testing.T, file *syntax.File) {
	t.Helper()
	containers := 0
	for _, function := range file.Functions {
		if function.TestContainer {
			containers++
		}
	}
	const want = 4
	if containers != want {
		t.Errorf("test containers = %d, want %d: %+v", containers, want, file.Functions)
	}
	if plain := functionNamed(t, file, "helper"); plain.TestContainer {
		t.Errorf("plain function flagged as container: %+v", plain)
	}
}

func skipWhereXDGIsIgnored(tb testing.TB) {
	tb.Helper()
	if runtime.GOOS == "darwin" {
		tb.Skip("os.UserCacheDir ignores XDG_CACHE_HOME on darwin, so the real cache is used")
	}
}

func lockDir(t *testing.T, dir string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

func TestSummarizeReadOnlyCache(t *testing.T) {
	tempDir, cacheDir := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", tempDir)
	capture := filepath.Join(t.TempDir(), "request-path")
	script := "echo \"$1\" > " + capture + "\necho '{\"lib/a.dart\": {}}'\n"
	exe := filepath.Join(cacheDir, "summary")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	lockDir(t, cacheDir)
	prepare := func(context.Context) (string, error) { return exe, nil }
	requests := []request{{Path: "lib/a.dart", Content: "void main() {}"}}
	files, err := summarizeWith(context.Background(), requests, prepare)
	if err != nil || files["lib/a.dart"] == nil {
		t.Fatalf("summarizeWith = %v, %v", files, err)
	}
	sent, readErr := os.ReadFile(capture)
	requestPath := strings.TrimSpace(string(sent))
	if readErr != nil || filepath.Dir(requestPath) != tempDir ||
		!strings.HasPrefix(filepath.Base(requestPath), "pulsarules-dart-request-") {
		t.Errorf("request file = %q, %v; want it under TMPDIR %q", sent, readErr, tempDir)
	}
}

func TestProviderSummaryInputs(t *testing.T) {
	t.Parallel()

	read := func(path string) ([]byte, bool) {
		return []byte("name: acme_shop\n"), path == "packages/shop/pubspec.yaml"
	}
	testCases := []struct {
		name string
		read func(string) ([]byte, bool)
		path string
		want string
	}{
		{"inside a package", read, "packages/shop/lib/a.dart", `"acme_shop" "packages/shop"`},
		{"outside every package", read, "tool/a.dart", `"" ""`},
		{"no reader", nil, "packages/shop/lib/a.dart", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := New().SummaryInputs(syntax.Corpus{Read: testCase.read})(testCase.path)
			if got != testCase.want {
				t.Fatalf("inputs = %q, want %q", got, testCase.want)
			}
		})
	}
}
