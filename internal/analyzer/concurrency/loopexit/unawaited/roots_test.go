package unawaited

import "testing"

func TestReader_Rooted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, importer, target, literal string
		want                            bool
	}{
		{name: "repo root", target: "app/repo.py", literal: "app.repo", want: true},
		{name: "package file", target: "app/__init__.py", literal: "app", want: true},
		{name: "src root", target: "src/lib/task.py", literal: "lib.task", want: true},
		{
			name: "project folder", importer: "svc/use.py",
			target: "svc/pkg/job.py", literal: "pkg.job", want: true,
		},
		{
			name: "project src", importer: "svc/tests/use.py",
			target: "svc/src/pkg/job.py", literal: "pkg.job", want: true,
		},
		{
			name: "neighbor project", importer: "other/use.py",
			target: "svc/pkg/job.py", literal: "pkg.job",
		},
		{
			name: "neighbor project src", importer: "other/use.py",
			target: "svc/src/pkg/job.py", literal: "pkg.job",
		},
		{name: "src that is a package", target: "api/src/logging.py", literal: "logging"},
		{name: "library name inside a package", target: "app/logging.py", literal: "logging"},
		{name: "name ending in the module", target: "mylogging.py", literal: "logging"},
		{name: "plain folder", target: "src/config/redis.py", literal: "redis"},
	}
	read := reader(func(name string) ([]byte, bool) {
		switch name {
		case "svc/pyproject.toml", "api/pyproject.toml", "api/src/__init__.py":
			return nil, true
		}
		return nil, false
	})
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := read.rooted(testCase.importer, testCase.target, testCase.literal)
			if got != testCase.want {
				t.Fatalf("rooted = %t, want %t", got, testCase.want)
			}
		})
	}
}
