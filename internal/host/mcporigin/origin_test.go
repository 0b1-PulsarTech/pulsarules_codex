package mcporigin

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

func TestSettle(t *testing.T) {
	t.Parallel()

	const seed = `{"mcpServers":{"mine":{}}}`
	testCases := []struct {
		name     string
		state    *State
		current  string
		wantFile string
		wantKept bool
	}{
		{"created and emptied is removed", &State{Created: true}, `{}`, "", false},
		{
			"created but still holding keys is saved",
			&State{Created: true}, `{"a":1}`, `{"a":1}`, true,
		},
		{
			"pre-existing and unchanged is restored byte for byte",
			&State{Original: []byte(seed)}, seed, seed, true,
		},
		{"no record saves the document", nil, `{"a":1}`, `{"a":1}`, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			mcpPath := filepath.Join(dir, "mcp.json")
			originPath := filepath.Join(dir, OriginFileName)
			if err := os.WriteFile(mcpPath, []byte(testCase.current), 0o600); err != nil {
				t.Fatalf("seed: %v", err)
			}
			if testCase.state != nil {
				if err := Record(originPath, *testCase.state); err != nil {
					t.Fatalf("record: %v", err)
				}
			}
			doc, err := jsondoc.Load(mcpPath)
			if err != nil {
				t.Fatalf("load: %v", err)
			}

			if err = Settle(doc, mcpPath, originPath); err != nil {
				t.Fatalf("settle: %v", err)
			}

			raw, readErr := os.ReadFile(mcpPath)
			if (readErr == nil) != testCase.wantKept {
				t.Fatalf("file kept = %v, want %v", readErr == nil, testCase.wantKept)
			}
			if testCase.wantKept && !jsonEqual(raw, testCase.wantFile) {
				t.Errorf("file = %s, want %s", raw, testCase.wantFile)
			}
			if _, statErr := os.Stat(originPath); statErr == nil {
				t.Errorf("origin record left behind")
			}
		})
	}
}

func jsonEqual(raw []byte, want string) bool {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return false
	}
	return buf.String() == want
}

func TestRecord_KeepsTheFirstState(t *testing.T) {
	t.Parallel()

	originPath := filepath.Join(t.TempDir(), OriginFileName)
	if err := Record(originPath, State{Created: true}); err != nil {
		t.Fatalf("first record: %v", err)
	}
	if err := Record(originPath, State{Original: []byte("{}")}); err != nil {
		t.Fatalf("second record: %v", err)
	}

	got, found := Read(originPath)

	if !found || !got.Created {
		t.Errorf("Read = %+v, %v; want the first state, Created", got, found)
	}
}

func TestObserve(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	missing, err := Observe(filepath.Join(dir, "absent.json"))
	if err != nil || !missing.Created {
		t.Errorf("absent file: %+v, %v; want Created", missing, err)
	}
	present := filepath.Join(dir, "present.json")
	if err = os.WriteFile(present, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := Observe(present)

	if err != nil || got.Created || string(got.Original) != `{"a":1}` {
		t.Errorf("present file: %+v, %v; want its bytes kept", got, err)
	}
}
