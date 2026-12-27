package cleanup

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestWatch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		isSignaled bool
		want       []string
	}{
		{
			name:       "a signal cleans before raising it again",
			isSignaled: true,
			want:       []string{"clean", "raise interrupt", "clean"},
		},
		{name: "release cleans", want: []string{"clean"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			signals := make(chan os.Signal, 1)
			raised := make(chan struct{})
			var got []string
			release := watch(
				signals,
				func() { got = append(got, "clean") },
				func(received os.Signal) {
					got = append(got, "raise "+received.String())
					close(raised)
				},
			)
			if testCase.isSignaled {
				signals <- os.Interrupt
				<-raised
			}
			release()
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("calls = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestIsAlive(t *testing.T) {
	t.Parallel()

	finished := exec.CommandContext(t.Context(), "true")
	if err := finished.Run(); err != nil {
		t.Fatal(err)
	}
	if !IsAlive(os.Getpid()) {
		t.Error("IsAlive() = false for this process, want true")
	}
	if IsAlive(finished.Process.Pid) {
		t.Error("IsAlive() = true for a finished process, want false")
	}
}
