package unawaited

import "testing"

func TestReader_Rooted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, target, literal string
		want                  bool
	}{
		{name: "repo root", target: "app/repo.py", literal: "app.repo", want: true},
		{name: "package file", target: "app/__init__.py", literal: "app", want: true},
		{name: "src root", target: "src/lib/task.py", literal: "lib.task", want: true},
		{name: "project folder", target: "svc/pkg/job.py", literal: "pkg.job", want: true},
		{name: "project src", target: "svc/src/pkg/job.py", literal: "pkg.job", want: true},
		{name: "library name inside a package", target: "app/logging.py", literal: "logging"},
		{name: "name ending in the module", target: "mylogging.py", literal: "logging"},
		{name: "plain folder", target: "src/config/redis.py", literal: "redis"},
	}
	read := reader(func(name string) ([]byte, bool) {
		return nil, name == "svc/pyproject.toml"
	})
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := read.rooted(testCase.target, testCase.literal); got != testCase.want {
				t.Fatalf("rooted = %t, want %t", got, testCase.want)
			}
		})
	}
}
