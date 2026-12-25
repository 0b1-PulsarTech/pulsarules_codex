package generatedingit

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type repoStub struct {
	isMerging bool
	mergeErr  error
	commits   []vcs.Commit
	rangeErr  error
	heads     map[vcs.BlobRef][]byte
	headsErr  error
}

func (stub repoStub) IsMerging() (bool, error) { return stub.isMerging, stub.mergeErr }

func (stub repoStub) RangeCommits(string) ([]vcs.Commit, error) {
	return stub.commits, stub.rangeErr
}

func (stub repoStub) BlobHeads([]vcs.BlobRef) (map[vcs.BlobRef][]byte, error) {
	return stub.heads, stub.headsErr
}

var (
	_ gitReader = repoStub{}

	errGit = errors.New("git unavailable")
)

func contextWith(params map[string]any, files ...pass.FileChange) *pass.Context {
	ctx := &pass.Context{ChangedFiles: files}
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}}
	}
	return ctx
}

func headerFile(path string) pass.FileChange {
	return pass.FileChange{Path: path, Generated: true, GeneratedHeader: true, Staged: true}
}

func handFile(path string) pass.FileChange {
	return pass.FileChange{Path: path, Staged: true}
}

func readFile(path string) pass.FileChange {
	return pass.FileChange{Path: path, HeaderRead: true, Staged: true}
}

func readHeaderFile(path string) pass.FileChange {
	return pass.FileChange{
		Path: path, GeneratedHeader: true, HeaderRead: true, Staged: true,
	}
}

type analyzeCase struct {
	name     string
	repo     repoStub
	params   map[string]any
	files    []pass.FileChange
	wantText string
	wantNone bool
}

func analyzeCases() []analyzeCase {
	ci := map[string]any{ParamGeneratedInGit: false}
	return []analyzeCase{
		{
			name:     "idle without the policy",
			files:    []pass.FileChange{headerFile("a.pb.go")},
			wantNone: true,
		},
		{
			name: "code committed by policy is idle", wantNone: true,
			params: map[string]any{ParamGeneratedInGit: true},
			files:  []pass.FileChange{headerFile("a.pb.go")},
		},
		{
			name:   "staged generated files under the ci policy",
			params: ci,
			files: []pass.FileChange{
				headerFile("a.pb.go"),
				handFile("b.go"),
				headerFile("c.sql.go"),
			},
			wantText: "a.pb.go, c.sql.go",
		},
		{
			name: "an unstaged generated file is ignored", params: ci, wantNone: true,
			files: []pass.FileChange{{Path: "a.pb.go", Generated: true, GeneratedHeader: true}},
		},
		{
			name:     "hand-written files pass",
			params:   ci,
			wantNone: true,
			files:    []pass.FileChange{handFile("b.go")},
		},
		{
			name: "allow glob accepts a path", wantText: "c.sql.go",
			params: map[string]any{ParamGeneratedInGit: false, ParamAllow: []any{"gen/**"}},
			files:  []pass.FileChange{headerFile("gen/a.pb.go"), headerFile("c.sql.go")},
		},
		{
			name: "a merge in progress is skipped", params: ci, wantNone: true,
			repo:  repoStub{isMerging: true},
			files: []pass.FileChange{headerFile("a.pb.go")},
		},
		{
			name: "an unreadable merge state is skipped", params: ci, wantNone: true,
			repo:  repoStub{mergeErr: errGit},
			files: []pass.FileChange{headerFile("a.pb.go")},
		},
	}
}

func deletionAndGlobCases() []analyzeCase {
	ci := map[string]any{ParamGeneratedInGit: false}
	return []analyzeCase{
		{
			name: "an untracked generated file is not judged", params: ci, wantNone: true,
			files: []pass.FileChange{{
				Path: "api/x.pb.go", Generated: true, GeneratedHeader: true,
				Staged: true, Deleted: true,
			}},
		},
		{
			name: "a deleted atlas migration is not judged", params: ci, wantNone: true,
			files: []pass.FileChange{
				{
					Path:      "db/migrations/20260101_init.sql",
					Generated: true,
					Staged:    true,
					Deleted:   true,
				},
			},
		},
		{
			name: "an atlas migration is committed source", params: ci, wantNone: true,
			files: []pass.FileChange{{
				Path: "db/migrations/20260101_init.sql", Generated: true, Staged: true,
			}},
		},
		{
			name: "a default generated glob judges a headerless file", params: ci,
			files:    []pass.FileChange{handFile("api/x.pb.go")},
			wantText: "api/x.pb.go",
		},
		{
			name:     "a configured generated glob adds to the defaults",
			params:   map[string]any{ParamGeneratedInGit: false, ParamGenerated: []any{"out/**"}},
			files:    []pass.FileChange{handFile("out/a.txt"), handFile("api/x.pb.go")},
			wantText: "out/a.txt, api/x.pb.go",
		},
		{
			name: "allow wins over a generated glob", wantNone: true,
			params: map[string]any{ParamGeneratedInGit: false, ParamAllow: []any{"api/**"}},
			files:  []pass.FileChange{handFile("api/x.pb.go")},
		},
		{
			name: "a deleted file matching a glob is not judged", params: ci, wantNone: true,
			files: []pass.FileChange{{Path: "api/x.pb.go", Staged: true, Deleted: true}},
		},
	}
}

func headerReadStagedCases() []analyzeCase {
	ci := map[string]any{ParamGeneratedInGit: false}
	return []analyzeCase{
		{
			name: "a read hand-written gen file passes", params: ci, wantNone: true,
			files: []pass.FileChange{readFile("cmd/confgen/config_gen.go")},
		},
		{
			name: "a read gen file with a header is judged", params: ci,
			files:    []pass.FileChange{readHeaderFile("cmd/confgen/config_gen.go")},
			wantText: "cmd/confgen/config_gen.go",
		},
		{
			name: "an unread gen file is judged by name", params: ci,
			files:    []pass.FileChange{handFile("cmd/confgen/config_gen.go")},
			wantText: "cmd/confgen/config_gen.go",
		},
		{
			name: "a project generated glob judges a read go file",
			params: map[string]any{
				ParamGeneratedInGit: false, ParamGenerated: []any{"**/zz_*.go"},
			},
			files:    []pass.FileChange{readFile("pkg/zz_tool.go")},
			wantText: "pkg/zz_tool.go",
		},
		{
			name: "a read default non-go file is judged by name", params: ci,
			files:    []pass.FileChange{readFile("app/x.g.dart")},
			wantText: "app/x.g.dart",
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(analyzeCases(), deletionAndGlobCases(), headerReadStagedCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(
				testCase.repo,
				"",
			).Analyze(contextWith(testCase.params, testCase.files...))
			if testCase.wantNone {
				if len(got) != 0 {
					t.Fatalf("findings = %+v, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0].Message, testCase.wantText) {
				t.Fatalf("findings = %+v, want one containing %q", got, testCase.wantText)
			}
			if got[0].Severity != finding.SeverityError || got[0].AnalyzerID != ID ||
				got[0].File != "" {
				t.Errorf("finding = %+v, want a fileless error from %s", got[0], ID)
			}
		})
	}
}

func TestAnalyze_NilRepo(t *testing.T) {
	t.Parallel()

	got := NewAnalyzer(nil, "").Analyze(contextWith(
		map[string]any{ParamGeneratedInGit: false}, headerFile("a.pb.go"),
	))
	if len(got) != 0 {
		t.Fatalf("findings = %+v, want none without a repository", got)
	}
}

func TestAnalyze_InvalidGlobs(t *testing.T) {
	t.Parallel()

	for _, param := range []string{ParamAllow, ParamGenerated} {
		got := NewAnalyzer(repoStub{}, "").Analyze(contextWith(
			map[string]any{ParamGeneratedInGit: false, param: []any{"[bad"}},
		))
		if len(got) != 1 || got[0].File != ".pulsarules.yaml" ||
			!strings.Contains(got[0].Message, "invalid "+param+" pattern") {
			t.Fatalf("%s: findings = %+v, want one config problem", param, got)
		}
	}
}
