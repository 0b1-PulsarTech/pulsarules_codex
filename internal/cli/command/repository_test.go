package command

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestOptionalRepository(t *testing.T) {
	t.Parallel()

	wiringErr := errors.New("boom: repository wiring failed")
	dir := t.TempDir()
	vcstest.Init(t, dir)
	present, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	testCases := []struct {
		name     string
		repo     *vcs.Repository
		repoErr  error
		wantNil  bool
		wantErr  error
		wantRoot string
	}{
		{name: "absent repository is a true nil", repoErr: vcs.ErrNoRepository, wantNil: true},
		{name: "wiring failure is returned", repoErr: wiringErr, wantNil: true, wantErr: wiringErr},
		{name: "present repository is returned", repo: present, wantRoot: present.Root()},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			open := func() (*vcs.Repository, error) { return testCase.repo, testCase.repoErr }

			repo, openErr := OptionalRepository(open)
			if !errors.Is(openErr, testCase.wantErr) {
				t.Fatalf("OptionalRepository() error = %v, want %v", openErr, testCase.wantErr)
			}
			if (repo == nil) != testCase.wantNil {
				t.Fatalf("repo == nil is %v, want %v (typed nil?)", repo == nil, testCase.wantNil)
			}
			if repo != nil && repo.Root() != testCase.wantRoot {
				t.Fatalf("Root() = %q, want %q", repo.Root(), testCase.wantRoot)
			}
		})
	}
}
