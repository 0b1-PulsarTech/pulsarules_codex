package guardcheck

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func manifestPath(root string) string {
	return filepath.Join(root, "knowledge", knowledge.ManifestFile)
}

func TestCheck_MissingManifestFails(t *testing.T) {
	t.Parallel()

	root := copiedRoot(t)
	idx, rnd := loadRoot(t, root)
	if err := os.Remove(manifestPath(root)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	got := Check(root, rnd)(idx)
	if len(got) != 1 || !strings.Contains(got[0], "guarantee manifest") {
		t.Errorf("Check with no manifest = %q, want one manifest problem", got)
	}
}

func TestCheck_UpdateThenLossThenUpdate(t *testing.T) {
	t.Parallel()

	root := copiedRoot(t)
	idx, rnd := loadRoot(t, root)
	if err := Update(root, idx, rnd); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := Check(root, rnd)(idx); len(got) != 0 {
		t.Fatalf("Check after Update = %q, want none", got)
	}
	raw, err := os.ReadFile(manifestPath(root))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	forged := string(raw) + "skill/commits\tblock\t0000000000000000\tbad: a vanished example\n"
	if err = os.WriteFile(manifestPath(root), []byte(forged), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got := Check(root, rnd)(idx)
	want := `skill/commits lost example block starting "bad: a vanished example"`
	if len(got) < 1 || got[0] != want || !strings.Contains(got[len(got)-1], UpdateFlag) {
		t.Errorf("Check = %q, want %q then the update hint", got, want)
	}
	if err = Update(root, idx, rnd); err != nil {
		t.Fatalf("Update again: %v", err)
	}
	if got = Check(root, rnd)(idx); len(got) != 0 {
		t.Errorf("Check after the second Update = %q, want none", got)
	}
}

func TestUpdate_RefusesTheEmbeddedCopy(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRoot(t, "")
	if err := Update("", idx, rnd); !errors.Is(err, ErrEmbeddedManifest) {
		t.Errorf("Update with no root = %v, want %v", err, ErrEmbeddedManifest)
	}
}

func TestEmbeddedManifest_LosesNothing(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRoot(t, "")
	raw, err := knowledge.ReadManifest("")
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	saved, err := Parse(string(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	current, err := Collect(idx, rnd, "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if got := Lost(saved, current); len(got) != 0 {
		t.Errorf("Lost = %q, want none", got)
	}
}
