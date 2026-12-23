package run

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRunner_StepGoFlagsExtendTheAmbientOnes(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		ambient string
		goEnv   string
		goErr   error
		stepEnv []string
		want    []string
	}{
		{
			name:    "an empty environment keeps what go env holds",
			goEnv:   "-trimpath\n",
			stepEnv: []string{"GOFLAGS=-tags=a,b"},
			want:    []string{"GOFLAGS=-trimpath -tags=a,b"},
		},
		{
			name:    "the environment wins over go env",
			ambient: "-trimpath -mod=vendor",
			goEnv:   "-buildvcs=false",
			stepEnv: []string{"GOFLAGS=-tags=a"},
			want:    []string{"GOFLAGS=-trimpath -mod=vendor -tags=a"},
		},
		{
			name:    "a flag named by both comes from the step, once",
			ambient: "-trimpath -tags=old --mod=mod",
			stepEnv: []string{"A=1", "GOFLAGS=-tags=new -trimpath -mod=vendor"},
			want:    []string{"A=1", "GOFLAGS=-tags=new -trimpath -mod=vendor"},
		},
		{
			name:    "no go to ask leaves the step flags",
			goErr:   errors.New("no go"),
			stepEnv: []string{"GOFLAGS=-tags=a"},
			want:    []string{"GOFLAGS=-tags=a"},
		},
		{
			name:    "a step without goflags is left alone",
			ambient: "-trimpath",
			stepEnv: []string{"A=1"},
			want:    []string{"A=1"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeStream{}
			runner := New(Options{
				Project: t.TempDir(), Settings: gatecfg.Settings{}, Stream: fake.stream,
				Getenv: func(string) string { return testCase.ambient },
				Exec: func(context.Context, process.Command) (process.Result, error) {
					return process.Result{Stdout: testCase.goEnv}, testCase.goErr
				},
			})
			step := extStep("go-test", "go", "test")
			step.Env = slices.Clone(testCase.stepEnv)
			runner.Run(t.Context(), gate.Plan{step})

			got := slices.DeleteFunc(fake.calls[0].Env, func(pair string) bool {
				return strings.HasPrefix(pair, "T")
			})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("env = %q, want %q", got, testCase.want)
			}
		})
	}
}
