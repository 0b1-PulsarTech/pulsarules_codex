package testmirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func goParams() pass.ParamSet {
	return pass.ParamSet{"extensions": []any{".go"}}
}

func goFile(pkg string) fixture {
	return fixture{file: &syntax.File{Package: pkg}}
}

func goTypes(pkg string) fixture {
	return fixture{file: &syntax.File{Package: pkg, WithoutLogic: true}}
}

func goTestFile() fixture { return fixture{file: &syntax.File{}, isTest: true} }

func single(path string, item fixture, want ...string) analyzeCase {
	return analyzeCase{
		name:    path,
		tree:    map[string]fixture{path: item},
		changed: []string{path},
		params:  goParams(),
		want:    want,
	}
}

func TestAnalyze_GoMirrors(t *testing.T) {
	t.Parallel()

	logic := goFile("billing")
	runCases(t, []analyzeCase{
		single("internal/billing/invoice.go", logic,
			"internal/billing/invoice.go:1: no test at internal/billing/invoice_test.go"),
		{
			name: "mirrored test exists",
			tree: map[string]fixture{
				"billing/a.go":      logic,
				"billing/a_test.go": goTestFile(),
			},
			changed: []string{"billing/a.go"},
			params:  goParams(),
		},
		{
			name: "test of a sibling does not cover it",
			tree: map[string]fixture{
				"billing/a.go":      logic,
				"billing/b_test.go": goTestFile(),
			},
			changed: []string{"billing/a.go"},
			params:  goParams(),
			want:    []string{"billing/a.go:1: no test at billing/a_test.go"},
		},
		{
			name:    "idle unless go is listed in extensions",
			tree:    map[string]fixture{"billing/a.go": logic},
			changed: []string{"billing/a.go"},
		},
		single("b/main.go", goFile("b"), "b/main.go:1: no test at b/main_test.go"),
	})
}

func TestAnalyze_GoPlatformVariants(t *testing.T) {
	t.Parallel()

	logic := goFile("plat")
	runCases(t, []analyzeCase{
		{
			name: "platform variants share one mirrored test",
			tree: map[string]fixture{
				"plat/run_linux.go":   logic,
				"plat/run_windows.go": logic,
				"plat/run_test.go":    goTestFile(),
			},
			changed: []string{"plat/run_linux.go", "plat/run_windows.go"},
			params:  goParams(),
		},
		{
			name: "os and arch suffix mirror the bare name",
			tree: map[string]fixture{
				"plat/run_linux_amd64.go": logic,
				"plat/run_test.go":        goTestFile(),
			},
			changed: []string{"plat/run_linux_amd64.go"},
			params:  goParams(),
		},
		{
			name: "a variant test of its own also covers it",
			tree: map[string]fixture{
				"plat/run_linux.go":      logic,
				"plat/run_linux_test.go": goTestFile(),
			},
			changed: []string{"plat/run_linux.go"},
			params:  goParams(),
		},
		{
			name:    "a variant with no test names the bare mirror",
			tree:    map[string]fixture{"plat/run_linux.go": logic},
			changed: []string{"plat/run_linux.go"},
			params:  goParams(),
			want:    []string{"plat/run_linux.go:1: no test at plat/run_test.go"},
		},
		single(
			"plat/run_other.go", logic,
			"plat/run_other.go:1: no test at plat/run_other_test.go",
		),
	})
}

func TestAnalyze_GoExemptions(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		single("b/types.go", goTypes("b")),
		single("cmd/x/main.go", goFile("main")),
		single("b/doc.go", goFile("b")),
		single("b/ports.go", goFile("b")),
		single("b/errors.go", goFile("b")),
		single("b/models.go", goFile("b")),
		single("b/mocks/repo.go", goFile("mocks")),
		single("b/mock_repo.go", goFile("b")),
		single("b/repo_mock.go", goFile("b")),
		single("b/gen.go", fixture{file: &syntax.File{Package: "b"}, generated: true}),
		single("b/a_test.go", goTestFile()),
	})
}
