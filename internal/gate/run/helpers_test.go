package run

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type scripted struct {
	out   string
	exit  int
	err   error
	sleep time.Duration
}

type fakeStream struct {
	mu    sync.Mutex
	calls []process.Command
	plan  []scripted
}

func (fake *fakeStream) stream(
	_ context.Context, cmd process.Command, sink process.Sink,
) (process.StreamResult, error) {
	fake.mu.Lock()
	call := len(fake.calls)
	fake.calls = append(fake.calls, cmd)
	fake.mu.Unlock()
	step := scripted{}
	if call < len(fake.plan) {
		step = fake.plan[call]
	}
	if step.sleep > 0 {
		<-time.NewTimer(step.sleep).C
	}
	if sink.Log != nil {
		if _, err := sink.Log.Write([]byte(step.out)); err != nil {
			return process.StreamResult{}, err
		}
	}
	return process.StreamResult{Tail: step.out, ExitCode: step.exit}, step.err
}

func extStep(id string, run ...string) gate.Step {
	return gate.Step{
		ID: id, Kind: gate.KindTest, Source: gate.SourceDefault, Dir: ".",
		Run: run, Timeout: time.Minute, Status: gate.StatusReady,
	}
}

func newRunner(t *testing.T, fake *fakeStream, settings gatecfg.Settings) *Runner {
	t.Helper()
	return New(Options{
		Project: t.TempDir(), LogDir: t.TempDir(), TmpDir: t.TempDir(),
		Binary: "/bin/pulsarules", Settings: settings, Stream: fake.stream,
	})
}
