package commitsize

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func renamed(oldPath, newPath string) vcs.NumstatEntry {
	return vcs.NumstatEntry{OldPath: oldPath, Path: newPath}
}

func embedHead(src string) map[vcs.BlobRef][]byte {
	return map[vcs.BlobRef][]byte{{Path: "data/embed.go"}: []byte(src)}
}

func embedMoveCases() []stagedCase {
	const mixed = "mixes 1 generated and 1 hand-written file"
	genRename := renamed("gen/a.json", "data/a.json")
	hostRename := renamed("gen/embed.go", "data/embed.go")
	params := pass.ParamSet{ParamGenerated: []string{"**/*.json"}}
	embeds := embedHead("package data\n\nimport \"embed\"\n\n//go:embed *.json\nvar FS embed.FS\n")
	return []stagedCase{
		{
			name:   "renaming generated files with their embedding Go file passes",
			repo:   repoStub{staged: []vcs.NumstatEntry{genRename, hostRename}, heads: embeds},
			params: params,
		},
		{
			name: "an unrelated hand edit beside the rename is flagged",
			repo: repoStub{
				staged: []vcs.NumstatEntry{genRename, hostRename, edit("x.go", 5)},
				heads:  embeds,
			},
			params: params,
			want:   []string{"mixes 1 generated and 1 hand-written file"},
		},
		{
			name: "a Go file that does not embed the generated files is flagged",
			repo: repoStub{
				staged: []vcs.NumstatEntry{genRename, hostRename},
				heads:  embedHead("package data\n\nvar Name = \"a\"\n"),
			},
			params: params,
			want:   []string{mixed},
		},
		{
			name: "an embedding Go file that also changed is flagged",
			repo: repoStub{
				staged: []vcs.NumstatEntry{
					genRename,
					{OldPath: "gen/embed.go", Path: "data/embed.go", Added: 3},
				},
				heads: embeds,
			},
			params: params,
			want:   []string{mixed},
		},
		{
			name: "a pattern that misses the renamed files is flagged",
			repo: repoStub{
				staged: []vcs.NumstatEntry{genRename, hostRename},
				heads:  embedHead("package data\n\n//go:embed *.txt\nvar FS string\n"),
			},
			params: params,
			want:   []string{mixed},
		},
		{
			name: "a generated file outside the host directory is not embedded by it",
			repo: repoStub{
				staged: []vcs.NumstatEntry{renamed("gen/x.json", "static/x.json"), hostRename},
				heads:  embedHead("package data\n\n//go:embed static\nvar FS string\n"),
			},
			params: params,
			want:   []string{mixed},
		},
	}
}

func TestAnalyze_EmbedMove(t *testing.T) {
	t.Parallel()

	for _, testCase := range embedMoveCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{Config: configured(testCase.params)}
			assertMessages(t, NewAnalyzer(testCase.repo, "").Analyze(ctx), testCase.want)
		})
	}
}

func TestAnalyze_EmbedMoveInHistory(t *testing.T) {
	t.Parallel()

	ref := vcs.BlobRef{Commit: "abcdef1234567", Path: "data/embed.go"}
	repo := repoStub{
		commits: []vcs.Commit{commitOf(
			"refactor: move data",
			renamed("gen/a.json", "data/a.json"), renamed("gen/embed.go", "data/embed.go"),
		)},
		heads: map[vcs.BlobRef][]byte{
			ref: []byte("package data\n\n//go:embed a.json\nvar Raw []byte\n"),
		},
	}
	ctx := &pass.Context{Config: configured(pass.ParamSet{ParamGenerated: []string{"**/*.json"}})}
	assertMessages(t, NewAnalyzer(repo, "main..HEAD").Analyze(ctx), nil)
}
