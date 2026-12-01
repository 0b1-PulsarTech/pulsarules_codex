package commitsize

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
	staged    []vcs.NumstatEntry
	stagedErr error
	commits   []vcs.Commit
	rangeErr  error
	heads     map[vcs.BlobRef][]byte
	headsErr  error
	isMerging bool
	mergeErr  error
}

func (repo repoStub) IsMerging() (bool, error) {
	return repo.isMerging, repo.mergeErr
}

func (repo repoStub) BlobHeads(refs []vcs.BlobRef) (map[vcs.BlobRef][]byte, error) {
	asked := map[vcs.BlobRef][]byte{}
	for _, ref := range refs {
		if head, found := repo.heads[ref]; found {
			asked[ref] = head
		}
	}
	return asked, repo.headsErr
}

func (repo repoStub) StagedNumstat() ([]vcs.NumstatEntry, error) {
	return repo.staged, repo.stagedErr
}

func (repo repoStub) RangeCommits(string) ([]vcs.Commit, error) {
	return repo.commits, repo.rangeErr
}

var (
	_ numstatReader = repoStub{}

	errGit = errors.New("git unavailable")
)

func edit(path string, added int) vcs.NumstatEntry {
	return vcs.NumstatEntry{Path: path, Added: added}
}

func configured(params pass.ParamSet) *pass.AnalysisConfig {
	return &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
}

type stagedCase struct {
	name    string
	repo    repoStub
	params  pass.ParamSet
	changed []pass.FileChange
	want    []string
}

func stagedCases() []stagedCase {
	return []stagedCase{
		{name: "nothing staged", repo: repoStub{}},
		{
			name: "a merge in progress is not judged",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("a.go", 5000)}, isMerging: true},
		},
		{
			name: "an unreadable merge state is silent",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("a.go", 5000)}, mergeErr: errGit},
		},
		{
			name: "at the limit passes",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("a.go", 900)}},
		},
		{
			name: "one over the limit is flagged",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("a.go", 901)}},
			want: []string{"staged changes: 901 hand-written lines added, max 900"},
		},
		{
			name: "lines add up across files",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("a.go", 500), edit("b.go", 401)}},
			want: []string{"901 hand-written lines added"},
		},
		{
			name:   "max_added is configurable",
			repo:   repoStub{staged: []vcs.NumstatEntry{edit("a.go", 51)}},
			params: pass.ParamSet{ParamMaxAdded: 50},
			want:   []string{"51 hand-written lines added, max 50"},
		},
		{
			name: "binary files count nothing",
			repo: repoStub{staged: []vcs.NumstatEntry{{Path: "logo.png", Binary: true}}},
		},
		{
			name: "lockfiles are exempt by default",
			repo: repoStub{staged: []vcs.NumstatEntry{
				edit("go.sum", 5000), edit("web/package-lock.json", 5000),
				edit("app/pubspec.lock", 5000), edit("tool/go.sum", 5000), edit("a.go", 3),
			}},
		},
		{
			name: "exempt adds to the defaults",
			repo: repoStub{staged: []vcs.NumstatEntry{
				edit("go.sum", 5000), edit("vendor/lib.go", 5000), edit("other.txt", 901),
			}},
			params: pass.ParamSet{ParamExempt: []string{"vendor/**"}},
			want:   []string{"901 hand-written lines added"},
		},
	}
}

func generatedCases() []stagedCase {
	return []stagedCase{
		{
			name: "generated only commit passes",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("api/user.pb.go", 4000)}},
		},
		{
			name: "mixed generated and hand-written is flagged",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("api/user.pb.go", 40), edit("a.go", 5)}},
			want: []string{"mixes 1 generated and 1 hand-written file"},
		},
		{
			name: "mixed is allowed when switched off",
			repo: repoStub{staged: []vcs.NumstatEntry{edit("api/user.pb.go", 40), edit("a.go", 5)}},
			params: pass.ParamSet{
				ParamAllowMixedGenerated: true,
			},
		},
		{
			name: "generated flag from the pipeline counts",
			repo: repoStub{
				staged: []vcs.NumstatEntry{edit("db/queries.go", 40), edit("a.go", 5)},
			},
			changed: []pass.FileChange{{Path: "db/queries.go", Generated: true}},
			want:    []string{"mixes 1 generated and 1 hand-written file"},
		},
		{
			name: "generated lines stay out of the limit",
			repo: repoStub{
				staged: []vcs.NumstatEntry{edit("api/user.pb.go", 4000), edit("a.go", 901)},
			},
			params: pass.ParamSet{
				ParamAllowMixedGenerated: true,
			},
			want: []string{
				"901 hand-written lines added, max 900 (4000 generated lines not counted)",
			},
		},
		{
			name:   "generated globs are configurable",
			repo:   repoStub{staged: []vcs.NumstatEntry{edit("out/x.txt", 40), edit("a.go", 5)}},
			params: pass.ParamSet{ParamGenerated: []string{"out/**"}},
			want:   []string{"mixes 1 generated and 1 hand-written file"},
		},
		{
			name: "generated globs add to the defaults",
			repo: repoStub{staged: []vcs.NumstatEntry{
				edit("out/x.txt", 4000), edit("api/user.pb.go", 4000), edit("a.go", 5),
			}},
			params: pass.ParamSet{ParamGenerated: []string{"out/**"}},
			want:   []string{"mixes 2 generated and 1 hand-written file"},
		},
		{name: "unreadable repo is silent", repo: repoStub{stagedErr: errGit}},
		{
			name:   "bad glob is reported",
			repo:   repoStub{staged: []vcs.NumstatEntry{edit("a.go", 1)}},
			params: pass.ParamSet{ParamGenerated: []string{"["}},
			want:   []string{`invalid generated pattern "["`},
		},
	}
}

func TestAnalyze_Staged(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(stagedCases(), generatedCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				Config:       configured(testCase.params),
				ChangedFiles: testCase.changed,
			}
			assertMessages(t, NewAnalyzer(testCase.repo, "").Analyze(ctx), testCase.want)
		})
	}
}

func TestAnalyze_NilRepoIsSilent(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer(nil, "").Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

type rangeCase struct {
	name string
	repo repoStub
	want []string
}

func commitOf(subject string, files ...vcs.NumstatEntry) vcs.Commit {
	return vcs.Commit{Hash: "abcdef1234567", Subject: subject, Files: files}
}

func rangeCases() []rangeCase {
	big := commitOf("feat: big", edit("a.go", 901))
	small := vcs.Commit{Hash: "1234567abcdef", Subject: "feat: small", Files: []vcs.NumstatEntry{
		edit("b.go", 10),
	}}
	return []rangeCase{
		{name: "empty range", repo: repoStub{}},
		{
			name: "only the oversized commit is flagged",
			repo: repoStub{commits: []vcs.Commit{small, big}},
			want: []string{"commit abcdef1 (feat: big): 901 hand-written lines added, max 900"},
		},
		{
			name: "staged changes are ignored in a range",
			repo: repoStub{
				staged:  []vcs.NumstatEntry{edit("a.go", 5000)},
				commits: []vcs.Commit{small},
			},
		},
		{
			name: "unreadable range is an error naming the range",
			repo: repoStub{rangeErr: errGit},
			want: []string{`cannot read the history range "main..HEAD": git unavailable`},
		},
	}
}

func headerCases() []rangeCase {
	schema := commitOf("feat: schema", edit("schema.go", 1000))
	ref := vcs.BlobRef{Commit: "abcdef1234567", Path: "schema.go"}
	return []rangeCase{
		{
			name: "header generated in git is not counted",
			repo: repoStub{
				commits: []vcs.Commit{schema},
				heads: map[vcs.BlobRef][]byte{
					ref: []byte("// Code generated by x. DO NOT EDIT.\n\npackage a\n"),
				},
			},
		},
		{
			name: "a submodule bump beside a generated file still flags the mix",
			repo: repoStub{
				commits: []vcs.Commit{commitOf(
					"feat: bump", edit("sm", 1), edit("h.go", 5), edit("zz.go", 1000),
				)},
				heads: map[vcs.BlobRef][]byte{
					{Commit: "abcdef1234567", Path: "h.go"}: []byte("package h\n"),
					{Commit: "abcdef1234567", Path: "zz.go"}: []byte(
						"// Code generated by x. DO NOT EDIT.\n\npackage z\n",
					),
				},
			},
			want: []string{"mixes 1 generated and 2 hand-written file(s)"},
		},
		{
			name: "a pure rename of a generated file is read for its header",
			repo: repoStub{
				commits: []vcs.Commit{commitOf(
					"feat: move", renamed("old/zz.go", "new/zz.go"), edit("h.go", 5),
				)},
				heads: map[vcs.BlobRef][]byte{
					{Commit: "abcdef1234567", Path: "h.go"}: []byte("package h\n"),
					{Commit: "abcdef1234567", Path: "new/zz.go"}: []byte(
						"// Code generated by x. DO NOT EDIT.\n\npackage z\n",
					),
				},
			},
			want: []string{"mixes 1 generated and 1 hand-written file(s)"},
		},
		{
			name: "plain header stays hand-written",
			repo: repoStub{
				commits: []vcs.Commit{schema},
				heads:   map[vcs.BlobRef][]byte{ref: []byte("package a\n")},
			},
			want: []string{"commit abcdef1 (feat: schema): 1000 hand-written lines added"},
		},
		{
			name: "header read failure is reported and globs still apply",
			repo: repoStub{
				commits: []vcs.Commit{commitOf("feat: big", edit("a.go", 901))}, headsErr: errGit,
			},
			want: []string{
				`cannot read generated headers in "main..HEAD": git unavailable`,
				"commit abcdef1 (feat: big): 901 hand-written lines added",
			},
		},
		{
			name: "glob matched files are not read",
			repo: repoStub{
				commits: []vcs.Commit{
					commitOf("feat: pb", edit("api/user.pb.go", 4000), edit("go.sum", 4000)),
				},
				headsErr: errGit,
			},
		},
	}
}

func TestAnalyze_Range(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(rangeCases(), headerCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer(testCase.repo, "main..HEAD").Analyze(&pass.Context{})
			assertMessages(t, got, testCase.want)
		})
	}
}

func assertMessages(t *testing.T, got []finding.Finding, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("findings = %+v, want %d matching %q", got, len(want), want)
	}
	for idx, hit := range got {
		if !strings.Contains(hit.Message, want[idx]) {
			t.Errorf("message = %q, want it to contain %q", hit.Message, want[idx])
		}
		if hit.Severity != finding.SeverityError {
			t.Errorf("severity = %v, want error", hit.Severity)
		}
	}
}
