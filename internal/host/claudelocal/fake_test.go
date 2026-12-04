package claudelocal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type fakeClaude struct {
	tb      testing.TB
	file    string
	project string
	entries map[string]Entry
	calls   []string
}

var _ Claude = (*fakeClaude)(nil)

func newFakeClaude(tb testing.TB, base string) *fakeClaude {
	tb.Helper()
	fake := &fakeClaude{
		tb:      tb,
		file:    filepath.Join(tb.TempDir(), ".claude.json"),
		project: ProjectKey(base),
		entries: map[string]Entry{},
	}
	fake.flush()
	return fake
}

func (fake *fakeClaude) Add(_, name string, entry Entry) error {
	fake.calls = append(fake.calls, "add "+name)
	fake.entries[name] = entry
	fake.flush()
	return nil
}

func (fake *fakeClaude) Remove(_, name string) error {
	fake.calls = append(fake.calls, "remove "+name)
	delete(fake.entries, name)
	fake.flush()
	return nil
}

func (fake *fakeClaude) seed(name string, entry Entry) {
	fake.entries[name] = entry
	fake.flush()
}

func (fake *fakeClaude) flush() {
	fake.tb.Helper()
	type scope struct {
		Servers map[string]Entry `json:"mcpServers"`
	}
	body, err := json.Marshal(map[string]map[string]scope{
		"projects": {fake.project: {Servers: fake.entries}},
	})
	if err != nil {
		fake.tb.Fatalf("marshal fake claude json: %v", err)
	}
	if err = os.WriteFile(fake.file, body, 0o600); err != nil {
		fake.tb.Fatalf("write fake claude json: %v", err)
	}
}

func (fake *fakeClaude) seedOwned(base, name string, entry Entry) {
	fake.tb.Helper()
	fake.seed(name, entry)
	owned, err := readRecord(base)
	if err != nil {
		fake.tb.Fatalf("read record: %v", err)
	}
	owned.own(name, entry, base)
	if err = owned.save(base); err != nil {
		fake.tb.Fatalf("save record: %v", err)
	}
}
