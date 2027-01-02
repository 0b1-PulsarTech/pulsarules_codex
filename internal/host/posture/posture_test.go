package posture

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const text = "Do the right thing.\n\nPush to the limits.\n\nMeasure first.\n"

func homesIn(root string) Homes {
	return Homes{
		User: root, Claude: filepath.Join(root, ".claude"),
		Opencode: filepath.Join(root, ".config", "opencode"),
		Codex:    filepath.Join(root, ".codex"), Gemini: filepath.Join(root, ".gemini"),
	}
}

func seed(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if target, isLink := strings.CutPrefix(body, "-> "); isLink {
			if err := os.Symlink(target, path); err != nil {
				t.Fatalf("link: %v", err)
			}
			continue
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
}

func treeOf(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		var name string
		name, err = filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if target, linkErr := os.Readlink(path); linkErr == nil {
			found[name] = "-> " + target
			return nil
		}
		var raw []byte
		raw, err = os.ReadFile(path)
		found[name] = string(raw)
		return err
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return found
}

func sameTree(first, second map[string]string) bool {
	if len(first) != len(second) {
		return false
	}
	for name, body := range first {
		if other, ok := second[name]; !ok || other != body {
			return false
		}
	}
	return true
}

func apply(t *testing.T, homes Homes, intent Intent) []Step {
	t.Helper()
	steps := Plan(homes, text, intent)
	if _, _, err := Apply(steps, text); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return steps
}

func actionsOf(steps []Step) []string {
	actions := make([]string, 0, len(steps))
	for _, step := range steps {
		actions = append(actions, step.Host+" "+string(step.Action))
	}
	return actions
}

func checkRoundTrip(t *testing.T, files map[string]string) map[string]string {
	t.Helper()
	root := t.TempDir()
	seed(t, root, files)
	homes := homesIn(root)
	apply(t, homes, IntentWrite)
	written := treeOf(t, root)
	for name, body := range files {
		if target, isLink := strings.CutPrefix(
			body,
			"-> ",
		); isLink &&
			written[name] != "-> "+target {
			t.Errorf("%s = %q, want the link kept", name, written[name])
		}
	}
	apply(t, homes, IntentRemove)
	return treeOf(t, root)
}

type blockedCase struct {
	name   string
	files  map[string]string
	lock   string
	want   []string
	detail string
}

func checkBlocked(t *testing.T, testCase blockedCase) {
	t.Helper()
	root := t.TempDir()
	seed(t, root, testCase.files)
	if testCase.lock != "" {
		if err := os.Chmod(filepath.Join(root, testCase.lock), 0o400); err != nil {
			t.Fatalf("chmod: %v", err)
		}
	}
	before := treeOf(t, root)
	host, _, _ := strings.Cut(testCase.want[0], " ")
	steps := apply(t, homesIn(root), IntentWrite)
	var got []string
	var details strings.Builder
	for _, step := range steps {
		if step.Host == host {
			got = append(got, step.Host+" "+string(step.Action))
			details.WriteString(step.Detail)
		}
	}
	if !slices.Equal(got, testCase.want) || !strings.Contains(details.String(), testCase.detail) {
		t.Errorf("steps = %q (%s), want %q", got, details.String(), testCase.want)
	}
	after := treeOf(t, root)
	for name, body := range before {
		if after[name] != body {
			t.Errorf("%s = %q, want %q", name, after[name], body)
		}
	}
}

func presentFor(t *testing.T, host string, files map[string]string) bool {
	t.Helper()
	root := t.TempDir()
	seed(t, root, files)
	return slices.ContainsFunc(Plan(homesIn(root), text, IntentWrite), func(step Step) bool {
		return step.Host == host && step.Action == ActionPresent
	})
}

func TestPosture_ReachesEachAgentByteForByte(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	steps := apply(t, homesIn(root), IntentWrite)
	want := []string{
		"claude write", "opencode write", "opencode write", "codex write", "antigravity write",
	}
	if got := actionsOf(steps); !slices.Equal(got, want) {
		t.Errorf("steps = %q, want %q", got, want)
	}
	ownFiles := []string{
		".claude/rules/pulsarules-posture.md",
		".config/opencode/pulsarules-posture.md",
		".codex/AGENTS.md",
		".gemini/config/rules/pulsarules-posture.md",
	}
	tree := treeOf(t, root)
	for _, name := range ownFiles {
		if !strings.Contains(tree[name], text) {
			t.Errorf("%s = %q, want the text byte for byte", name, tree[name])
		}
	}
	if !strings.HasPrefix(tree[ownFiles[3]], "---\ntrigger: always_on\n") {
		t.Errorf("antigravity rule = %q, want the trigger first", tree[ownFiles[3]])
	}
	wired := `"` + filepath.Join(root, ownFiles[1]) + `"`
	if config := tree[".config/opencode/opencode.json"]; !strings.Contains(config, wired) {
		t.Errorf("opencode.json = %q, want %s listed", config, wired)
	}
}

func TestPlan_WritesNothing(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	seed(t, root, map[string]string{".codex/AGENTS.md": "mine"})
	before := treeOf(t, root)
	if steps := Plan(homesIn(root), text, IntentWrite); len(steps) != 5 {
		t.Errorf("steps = %q, want five", actionsOf(steps))
	}
	if after := treeOf(t, root); !sameTree(before, after) {
		t.Errorf("tree = %q, want %q", after, before)
	}
}

func TestApply_Twice(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	homes := homesIn(root)
	apply(t, homes, IntentWrite)
	first := treeOf(t, root)
	steps := Plan(homes, text, IntentWrite)
	applied, _, err := Apply(steps, text)
	if err != nil || applied != 0 {
		t.Errorf(
			"second run applied = %d (%v) with %q, want nothing",
			applied,
			err,
			actionsOf(steps),
		)
	}
	if second := treeOf(t, root); !sameTree(first, second) {
		t.Errorf("tree = %q, want %q", second, first)
	}
}

func TestPlan_WarnsOfTextReadTwice(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	homes := homesIn(root)
	apply(t, homes, IntentWrite)
	seed(t, root, map[string]string{
		".claude/CLAUDE.md": text, ".gemini/GEMINI.md": text,
		".codex/AGENTS.md": text + "\n<!-- pulsarules:posture begin -->\n" + text +
			"<!-- pulsarules:posture end -->\n",
	})
	repeated := 0
	for _, step := range Plan(homes, text, IntentWrite) {
		if step.Action == ActionPresent &&
			strings.Contains(step.Detail, "posture --remove --target "+step.Host) {
			repeated++
		}
	}
	if repeated != 4 {
		t.Errorf("repeated = %d, want every agent told to remove our copy", repeated)
	}
}

func TestApply_GoesOnPastAFailedAgent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	seed(t, root, map[string]string{".claude/rules": "-> ../gone", ".codex/AGENTS.md": "a\n"})
	homes := homesIn(root)
	applied, _, err := Apply(Plan(homes, text, IntentWrite), text)
	if !errors.Is(err, fs.ErrExist) || applied != 4 {
		t.Errorf("Apply = %d, %v, want the other four steps and the claude error", applied, err)
	}
	want := []string{
		"claude write", "opencode none", "opencode none", "codex none", "antigravity none",
	}
	if got := actionsOf(Plan(homes, text, IntentWrite)); !slices.Equal(got, want) {
		t.Errorf("steps left = %q, want %q", got, want)
	}
}
