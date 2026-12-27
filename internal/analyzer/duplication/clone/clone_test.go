package clone

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const helperBody = `func formatTime(value int) string {
	text := fmt.Sprint(value)
	if len(text) < 2 {
		text = "0" + text
	}
	text += "s"
	return text
}
`

func pkgFile(name, body string) string {
	return "package " + name + "\n\nimport \"fmt\"\n\n" + body + "\nvar _ = fmt.Sprint\n"
}

func runClone(t *testing.T, files map[string]string, params pass.ParamSet) []string {
	t.Helper()

	ctx := goContext(files)
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}}
	}
	found := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(found))
	for _, item := range found {
		got = append(got, fmt.Sprintf(
			"%s:%d:%s", filepath.ToSlash(item.File), item.Line, item.Message,
		))
	}
	slices.Sort(got)
	return got
}

func configRow(problem string) string {
	return ".pulsarules.yaml:0:" + problem
}

func copies(body string, names ...string) map[string]string {
	files := make(map[string]string, len(names))
	for _, name := range names {
		files[name+"/"+name+".go"] = pkgFile(name, body)
	}
	return files
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	renamed := strings.Replace(helperBody, "text += \"s\"", "text += \"ms\"", 1)
	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name:  "three packages flagged",
			files: copies(helperBody, "aa", "bb", "cc"),
			want: []string{
				"aa/aa.go:5:func formatTime is copied across packages",
				"bb/bb.go:5:func formatTime is copied across packages",
				"cc/cc.go:5:func formatTime is copied across packages",
			},
		},
		{
			name:  "two packages are flagged by default",
			files: copies(helperBody, "aa", "bb"),
			want: []string{
				"aa/aa.go:5:func formatTime is copied across packages",
				"bb/bb.go:5:func formatTime is copied across packages",
			},
		},
		{
			name: "a changed body breaks the group",
			files: map[string]string{
				"aa/aa.go": pkgFile("aa", helperBody),
				"bb/bb.go": pkgFile("bb", renamed),
			},
		},
		{
			name:   "min_packages zero turns it off",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": 0},
		},
		{
			name:   "min_packages lowered to two",
			files:  copies(helperBody, "aa", "bb"),
			params: pass.ParamSet{"min_packages": 2},
			want: []string{
				"aa/aa.go:5:func formatTime is copied across packages",
				"bb/bb.go:5:func formatTime is copied across packages",
			},
		},
		{
			name:   "min_statements raised past the helper",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_statements": 20},
		},
		{
			name:   "allow names the func",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"allow": []any{"formatTime"}},
		},
		{name: "empty tree"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Config(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name:   "min_packages one is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": 1},
			want:   []string{configRow("min_packages: must be 0 or at least 2")},
		},
		{
			name:   "negative min_packages is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": -4},
			want:   []string{configRow("min_packages: want a whole number, 0 or more")},
		},
		{
			name:   "non numeric min_packages is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": "many"},
			want:   []string{configRow("min_packages: want a whole number, 0 or more")},
		},
		{
			name:   "min_test_packages one is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_test_packages": 1},
			want:   []string{configRow("min_test_packages: must be 0 or at least 2")},
		},
		{
			name:   "negative min_statements is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_statements": -1},
			want:   []string{configRow("min_statements: want a whole number, 0 or more")},
		},
		{
			name:   "negative min_words is a config finding",
			files:  copies(helperBody, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_words": -1},
			want:   []string{configRow("min_words: want a whole number, 0 or more")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Skips(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "generated files are ignored",
			files: map[string]string{
				"aa/aa.go": "// Code generated by tool. DO NOT EDIT.\n\n" + pkgFile(
					"aa",
					helperBody,
				),
				"bb/bb.go": "// Code generated by tool. DO NOT EDIT.\n\n" + pkgFile(
					"bb",
					helperBody,
				),
				"cc/cc.go": "// Code generated by tool. DO NOT EDIT.\n\n" + pkgFile(
					"cc",
					helperBody,
				),
			},
		},
		{
			name: "String methods are skipped",
			files: copies(
				strings.NewReplacer("func formatTime(value int) string", "func (v T) String() string").
					Replace(helperBody),
				"aa",
				"bb",
				"cc",
			),
		},
		{
			name: "same package twice counts once",
			files: map[string]string{
				"aa/aa.go": pkgFile("aa", helperBody),
				"aa/ab.go": pkgFile("aa", helperBody),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_SkipPaths(t *testing.T) {
	t.Parallel()

	const testMainBody = `func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
`

	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "vendor paths are skipped",
			files: map[string]string{
				"vendor/aa/aa.go": pkgFile("aa", helperBody),
				"vendor/bb/bb.go": pkgFile("bb", helperBody),
				"vendor/cc/cc.go": pkgFile("cc", helperBody),
			},
		},
		{
			name: "main is skipped",
			files: copies(
				strings.Replace(helperBody, "formatTime(value int) string", "main() string", 1),
				"aa",
				"bb",
				"cc",
			),
		},
		{
			name: "init is skipped",
			files: copies(
				strings.Replace(helperBody, "formatTime(value int) string", "init() string", 1),
				"aa",
				"bb",
				"cc",
			),
		},
		{
			name: "TestMain is skipped",
			files: map[string]string{
				"aa/aa_test.go": pkgFile("aa", testMainBody),
				"bb/bb_test.go": pkgFile("bb", testMainBody),
				"cc/cc_test.go": pkgFile("cc", testMainBody),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NoSources(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestAnalyze_Counting(t *testing.T) {
	t.Parallel()

	const switchBody = `func kind(k int) string {
	switch k {
	case 1:
		return "a"
	case 2:
		return "b"
	}
	return ""
}
`
	const oneCaseBody = `func kind(k int) string {
	switch k {
	case 1:
		return "a"
	}
	return ""
}
`
	const goroutineBody = `func run() {
	go func() {
		a()
		b()
		c()
	}()
}
`
	const emptyBody = `func pad() {
	;
	;
	;
	one()
}
`

	testCases := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{name: "case clauses do not count", files: copies(oneCaseBody, "aa", "bb", "cc")},
		{
			name:  "real statements still reach four",
			files: copies(switchBody, "aa", "bb", "cc"),
			want:  3,
		},
		{name: "func literal bodies do not count", files: copies(goroutineBody, "aa", "bb", "cc")},
		{name: "empty statements do not count", files: copies(emptyBody, "aa", "bb", "cc")},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, pass.ParamSet{"min_statements": 4})
			if len(got) != testCase.want {
				t.Fatalf("got %q, want %d rows", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Grouping(t *testing.T) {
	t.Parallel()

	const methodBody = `func (item box) formatTime(value int) string {
	text := fmt.Sprint(value)
	if len(text) < 2 {
		text = "0" + text
	}
	text += "s"
	return text
}
`
	testCases := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{
			name:  "methods are never candidates",
			files: copies(methodBody, "aa", "bb", "cc"),
		},
		{
			name: "method and func with the same body do not group",
			files: map[string]string{
				"aa/aa.go": pkgFile("aa", helperBody),
				"bb/bb.go": pkgFile("bb", methodBody),
				"cc/cc.go": pkgFile("cc", methodBody),
			},
		},
		{
			name: "different signatures do not group",
			files: map[string]string{
				"aa/aa.go": pkgFile("aa", helperBody),
				"bb/bb.go": pkgFile(
					"bb",
					strings.Replace(helperBody, "value int", "value int64", 1),
				),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := runClone(t, testCase.files, nil)
			if len(got) != testCase.want {
				t.Fatalf("got %q, want %d rows", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_UnreadableFile(t *testing.T) {
	t.Parallel()

	files := copies(helperBody, "aa", "bb", "cc")
	files["dd/dd.go"] = "package dd\n\nfunc broken( {\n"
	if got := runClone(t, files, nil); len(got) != 3 {
		t.Fatalf("got %q, want 3 rows", got)
	}
}

func TestAnalyze_Suggestion(t *testing.T) {
	t.Parallel()

	found := NewAnalyzer().Analyze(goContext(copies(helperBody, "aa", "bb", "cc")))
	if len(found) != 3 {
		t.Fatalf("got %d findings, want 3", len(found))
	}
	want := "move the helper into one shared home and import it; other sites: bb/bb.go:5, cc/cc.go:5"
	if found[0].Suggestion != want {
		t.Fatalf("got %q, want %q", found[0].Suggestion, want)
	}
}
