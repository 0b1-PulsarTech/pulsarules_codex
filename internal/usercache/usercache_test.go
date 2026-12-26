package usercache

import (
	"errors"
	"os"
	"testing"
)

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestDir(t *testing.T) {
	home := t.TempDir()
	chosen := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LocalAppData", home)
	t.Setenv("XDG_CACHE_HOME", "")
	platform, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("UserCacheDir: %v", err)
	}
	testCases := []struct {
		name    string
		cache   string
		want    string
		wantErr error
	}{
		{name: "the variable wins on every platform", cache: chosen, want: chosen},
		{name: "an empty variable takes the platform default", want: platform},
		{name: "a relative variable is refused", cache: "cache", wantErr: ErrRelativeDir},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", testCase.cache)
			got, dirErr := Dir()
			if got != testCase.want || !errors.Is(dirErr, testCase.wantErr) {
				t.Fatalf("Dir() = %q, %v; want %q, %v",
					got, dirErr, testCase.want, testCase.wantErr)
			}
		})
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestDir_NoHome(t *testing.T) {
	for _, name := range []string{"HOME", "LocalAppData", "XDG_CACHE_HOME"} {
		t.Setenv(name, "")
	}
	if got, err := Dir(); err == nil || got != "" {
		t.Fatalf("Dir() = %q, %v; want an error and no path", got, err)
	}
}
