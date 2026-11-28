package command

import (
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestApply(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		want    bool
		wantErr error
	}{
		{name: "dry by default"},
		{name: "explicit dry run", args: []string{"--dry-run"}},
		{name: "apply writes", args: []string{"--apply"}, want: true},
		{name: "both is a usage error", args: []string{"--apply", "--dry-run"}, wantErr: ErrUsage},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var mode Apply
			flagSet := flag.NewFlagSet("x", flag.ContinueOnError)
			mode.BindApply(flagSet)
			if err := flagSet.Parse(testCase.args); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			got, err := mode.Enabled()
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Enabled() error = %v, want %v", err, testCase.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "\n") {
				t.Errorf("usage error spans lines: %q", err)
			}
			if got != testCase.want {
				t.Errorf("Enabled() = %v, want %v", got, testCase.want)
			}
		})
	}
}
