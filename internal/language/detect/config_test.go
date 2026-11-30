package detect

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeLegacy(t *testing.T, repoDir, body string) {
	t.Helper()

	if err := os.WriteFile(
		filepath.Join(repoDir, ConfigFileName),
		[]byte(body),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		body    string
		want    []string
		wantOK  bool
		wantErr bool
	}{
		{name: "no legacy file"},
		{name: "empty list", body: `{"languages":[]}`, wantOK: true},
		{name: "single language", body: `{"languages":["go"]}`, want: []string{"go"}, wantOK: true},
		{
			name:   "several languages come back sorted",
			body:   `{"languages":["svelte","dart","typescript"]}`,
			want:   []string{"dart", "svelte", "typescript"},
			wantOK: true,
		},
		{name: "malformed json", body: "{bad", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repoDir := t.TempDir()
			if testCase.body != "" {
				writeLegacy(t, repoDir, testCase.body)
			}
			got, ok, err := LoadConfig(repoDir)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("LoadConfig err = %v, want error: %v", err, testCase.wantErr)
			}
			if ok != testCase.wantOK {
				t.Fatalf("LoadConfig ok = %v, want %v", ok, testCase.wantOK)
			}
			if !slices.Equal(got.Strings(), slices.Concat([]string{}, testCase.want)) {
				t.Errorf("LoadConfig = %v, want %v", got.Strings(), testCase.want)
			}
		})
	}
}

func TestRemoveConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		write     bool
		wantFound bool
	}{
		{name: "removes an existing config", write: true, wantFound: true},
		{name: "no-op when nothing was written", write: false, wantFound: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repoDir := t.TempDir()
			if testCase.write {
				writeLegacy(t, repoDir, `{"languages":["go"]}`)
			}
			removed, err := RemoveConfig(repoDir)
			if err != nil {
				t.Fatalf("RemoveConfig err = %v", err)
			}
			if removed != testCase.wantFound {
				t.Errorf("RemoveConfig removed = %v, want %v", removed, testCase.wantFound)
			}
			if _, statErr := os.Stat(
				filepath.Join(repoDir, ConfigFileName),
			); !os.IsNotExist(
				statErr,
			) {
				t.Errorf("expected %s to be gone, stat err = %v", ConfigFileName, statErr)
			}
		})
	}
}
