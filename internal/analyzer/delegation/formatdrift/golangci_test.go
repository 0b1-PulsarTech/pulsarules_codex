package formatdrift

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestGolangciMaxLen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{name: "no config", files: map[string]string{}},
		{
			name: "v2 formatter setting",
			files: map[string]string{
				".golangci.yml": "formatters:\n  settings:\n    golines:\n      max-len: 120\n",
			},
			want: 120,
		},
		{
			name: "v1 lll setting in yaml extension",
			files: map[string]string{
				".golangci.yaml": "linters-settings:\n  lll:\n    line-length: 90\n",
			},
			want: 90,
		},
		{
			name: "v2 lll setting",
			files: map[string]string{
				".golangci.yml": "linters:\n  settings:\n    lll:\n      line-length: 110\n",
			},
			want: 110,
		},
		{
			name: "v2 golines wins over v1 lll",
			files: map[string]string{
				".golangci.yml": "formatters:\n  settings:\n    golines:\n      max-len: 120\n" +
					"linters-settings:\n  lll:\n    line-length: 90\n",
			},
			want: 120,
		},
		{
			name: "golines under the v1 key is not a golangci key",
			files: map[string]string{
				".golangci.yml": "linters-settings:\n  golines:\n    max-len: 90\n",
			},
		},
		{
			name:  "config without golines",
			files: map[string]string{".golangci.yml": "run:\n  timeout: 1m\n"},
		},
		{name: "invalid yaml", files: map[string]string{".golangci.yml": "a: ["}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			files := fstest.MapFS{}
			for name, text := range testCase.files {
				files[name] = &fstest.MapFile{Data: []byte(text)}
			}
			provider := source.NewFSProvider(files, "", source.SkipSet{})
			if got := golangciMaxLen(provider); got != testCase.want {
				t.Fatalf("got %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestGolangciMaxLen_NilProvider(t *testing.T) {
	t.Parallel()

	if got := golangciMaxLen(nil); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}
