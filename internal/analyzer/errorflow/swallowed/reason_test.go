package swallowed

import "testing"

func TestIsReason(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		comment string
		want    bool
	}{
		{"# Already disconnected", true},
		{"# best-effort", true},
		{"// Closing twice is harmless here.", true},
		{"// ignore the error, the panel is closed", true},
		{"# noqa: BLE001 - already closed", true},
		{"/* ignore */", false},
		{"/* do nothing */", false},
		{"// no op", false},
		{"// no-op", false},
		{"# ignore this", false},
		{"# ignore the error", false},
		{"// intentionally empty", false},
		{"// TODO: handle", false},
		{"// TODO: handle the reconnect later", false},
		{"# FIXME report it to the user", false},
		{"# disconnected", false},
		{"# noqa: BLE001, S110", false},
		{"# 42", false},
		{"//", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.comment, func(t *testing.T) {
			t.Parallel()

			if got := isReason(withoutDirectives(testCase.comment)); got != testCase.want {
				t.Fatalf("isReason(%q) = %v, want %v", testCase.comment, got, testCase.want)
			}
		})
	}
}
