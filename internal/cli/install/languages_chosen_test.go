package install

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLanguages_IsChosen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		global    bool
		flag      []string
		yaml      string
		wantChose bool
	}{
		{name: "a detected set is not chosen", yaml: "", wantChose: false},
		{name: "a flag is chosen", flag: []string{"go"}, wantChose: true},
		{name: "a config list is chosen", yaml: "version: 1\nlanguages: [go]\n", wantChose: true},
		{name: "a global flag never prunes", global: true, flag: []string{"go"}, wantChose: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if err := os.WriteFile(
				filepath.Join(dir, "main.go"),
				[]byte("package x\n"),
				0o600,
			); err != nil {
				t.Fatalf("seed: %v", err)
			}
			if testCase.yaml != "" {
				seed := []byte(testCase.yaml)
				if err := os.WriteFile(
					filepath.Join(dir, ".pulsarules.yaml"),
					seed,
					0o600,
				); err != nil {
					t.Fatalf("seed yaml: %v", err)
				}
			}
			cfg := installConfig{absBase: dir, global: testCase.global}
			cmd := &Command{languages: testCase.flag}
			_, isChosen, err := resolveLanguages(cfg, loadFacts(cmd, cfg, io.Discard))
			if err != nil {
				t.Fatalf("resolveLanguages: %v", err)
			}
			if isChosen != testCase.wantChose {
				t.Errorf("isChosen = %v, want %v", isChosen, testCase.wantChose)
			}
		})
	}
}
