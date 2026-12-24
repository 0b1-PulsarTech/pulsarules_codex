package gitrun

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestCall_Run(t *testing.T) {
	repo := newRepo(t)
	index := filepath.Join(t.TempDir(), "index")
	env := []string{indexVariable + "=" + index}
	vcstest.GitWithEnv(t, repo, env, "read-tree", "--empty")

	testCases := []struct {
		name  string
		index string
		want  string
	}{
		{name: "inherited index is dropped", want: "a.txt"},
		{name: "given index is read", index: index, want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(indexVariable, index)

			call := Call{Dir: repo, Index: testCase.index, Args: []string{"ls-files"}}
			got, err := call.Run(t.Context())
			if err != nil || got != testCase.want {
				t.Fatalf("Run = %q, %v; want %q", got, err, testCase.want)
			}
		})
	}
}

func TestCall_Run_Failure(t *testing.T) {
	t.Parallel()

	call := Call{Dir: t.TempDir(), Timeout: time.Minute, Args: []string{"rev-parse", "HEAD"}}
	_, err := call.Run(t.Context())
	if _, ok := errors.AsType[*process.Error](err); !ok {
		t.Fatalf("Run err = %v, want *process.Error", err)
	}
}

func TestCall_Environ(t *testing.T) {
	t.Setenv("GIT_DIR", "/work/acme/decoy")
	t.Setenv(indexVariable, "/work/acme/decoy/index")

	env := Call{Index: "/work/acme/index"}.Environ()
	want := indexVariable + "=/work/acme/index"
	if !slices.Contains(env, want) || slices.Contains(env, "GIT_DIR=/work/acme/decoy") ||
		slices.Contains(env, indexVariable+"=/work/acme/decoy/index") {
		t.Fatalf("Environ = %q, want only %q among the selectors", env, want)
	}
}
