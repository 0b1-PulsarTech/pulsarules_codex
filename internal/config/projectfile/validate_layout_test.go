package projectfile

import "testing"

func TestValidateLayout(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"go-base", "version: 1\nlayout: go-base\n", ""},
		{"go-service", "version: 1\nlayout: go-service\n", ""},
		{"unset", "version: 1\n", ""},
		{
			"unknown layout",
			"version: 1\nlayout: foo\n",
			`layout: unknown layout "foo" (want go-base|go-service)`,
		},
		{
			"case differs",
			"version: 1\nlayout: Go-Base\n",
			`layout: unknown layout "Go-Base" (want go-base|go-service)`,
		},
	})
}
