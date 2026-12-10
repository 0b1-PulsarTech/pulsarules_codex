package run

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

const (
	jsonFailB = `{"Action":"fail","Package":"x/b"}` + "\n"
)

var errExit = errors.New("exit status 1")

func goTest(decoder string) gate.Step {
	step := extStep("go-test", "go", "test", "-p", "4", "-json", "./...")
	step.Decoder = decoder
	return step
}

func TestRunner_FlakyFailedOnlyRerun(t *testing.T) {
	t.Parallel()

	const jsonPassA = `{"Action":"pass","Package":"x/a"}` + "\n"
	const jsonPassB = `{"Action":"pass","Package":"x/b"}` + "\n"
	fake := &fakeStream{plan: []scripted{
		{out: jsonPassA + jsonFailB, exit: 1, err: errExit},
		{out: jsonPassB},
	}}
	got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 1}).Run(
		t.Context(), gate.Plan{goTest("go-test-json")},
	)
	want := []string{"test", "-json", "-p", "1", "x/b"}
	if len(fake.calls) != 2 || !slices.Equal(fake.calls[1].Args, want) {
		t.Fatalf("calls = %+v, want a rerun with %v", fake.calls, want)
	}
	step := got.Steps[0]
	if step.Status != report.Flaky || step.Reruns != 1 || !strings.Contains(step.Summary, "x/b") {
		t.Errorf("step = %+v, want flaky after 1 rerun naming x/b", step)
	}
	if got.ExitCode() != 0 {
		t.Errorf("ExitCode() = %d, want 0 for a flaky pass", got.ExitCode())
	}
}

func TestRunner_FlakyWholeRerunWithoutDecoder(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{plan: []scripted{{exit: 1, err: errExit}, {}}}
	got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 1}).Run(
		t.Context(), gate.Plan{goTest("")},
	)
	if !slices.Equal(fake.calls[1].Args, fake.calls[0].Args) {
		t.Errorf("rerun args = %v, want the first run's %v", fake.calls[1].Args, fake.calls[0].Args)
	}
	if got.Steps[0].Status != report.Flaky {
		t.Errorf("status = %s, want flaky", got.Steps[0].Status)
	}
}

func TestRunner_StillFailingAfterRerun(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{plan: []scripted{
		{out: jsonFailB, exit: 1, err: errExit}, {out: jsonFailB, exit: 1, err: errExit},
	}}
	got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 1}).Run(
		t.Context(), gate.Plan{goTest("go-test-json")},
	)
	step := got.Steps[0]
	if step.Status != report.Fail || step.Reruns != 1 || got.ExitCode() != 1 {
		t.Errorf("step = %+v exit %d, want fail after 1 rerun and exit 1", step, got.ExitCode())
	}
}

func TestRunner_NoRerunWhenDisabled(t *testing.T) {
	t.Parallel()

	fake := &fakeStream{plan: []scripted{{exit: 1, err: errExit}, {}}}
	got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 0}).Run(
		t.Context(), gate.Plan{goTest("")},
	)
	if len(fake.calls) != 1 || got.Steps[0].Status != report.Fail {
		t.Errorf(
			"calls = %d status = %s, want 1 call and fail",
			len(fake.calls),
			got.Steps[0].Status,
		)
	}
}

func TestRunner_SignalExitIsNeverRerunNorFlaky(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		decoder string
		exit    int
	}{
		{"go test killed by a signal", "go-test-json", -1},
		{"plain step killed by a signal", "", -1},
		{"go test usage error", "go-test-json", 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeStream{plan: []scripted{
				{out: jsonFailB, exit: testCase.exit, err: errExit}, {},
			}}
			got := newRunner(t, fake, gatecfg.Settings{FlakeReruns: 1}).Run(
				t.Context(), gate.Plan{goTest(testCase.decoder)},
			)
			step := got.Steps[0]
			if len(fake.calls) != 1 || step.Status != report.Fail || got.ExitCode() != 1 {
				t.Errorf(
					"calls = %d step = %+v, want one call and a failure",
					len(fake.calls),
					step,
				)
			}
		})
	}
}
