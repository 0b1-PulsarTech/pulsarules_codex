package claudelocal

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

func goplsServers() []mcpserver.Server {
	return []mcpserver.Server{{Name: "gopls", Command: "gopls", Args: []string{"mcp"}}}
}

func goplsEntry() Entry { return Entry{Command: "gopls", Args: []string{"mcp"}} }

func newWiring(tb testing.TB) (Wiring, *fakeClaude) {
	tb.Helper()
	base := tb.TempDir()
	if err := os.MkdirAll(filepath.Join(base, ".git"), 0o750); err != nil {
		tb.Fatalf("git dir: %v", err)
	}
	fake := newFakeClaude(tb, base)
	return Wiring{Claude: fake, Base: base, ClaudeJSON: fake.file}, fake
}

func oldInstall(tb testing.TB, base, extra string) string {
	tb.Helper()
	path := filepath.Join(base, ".mcp.json")
	body := `{"mcpServers": {"gopls": {"command": "gopls", "args": ["mcp"], "cwd": "` +
		base + `"}` + extra + `}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		tb.Fatalf("seed .mcp.json: %v", err)
	}
	return path
}

func TestWire_WritesLocalScopeNotTheProjectFile(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)

	res, err := wiring.Wire(goplsServers())
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	if !slices.Equal(res.Wired, []string{"gopls"}) || !fake.entries["gopls"].Same(goplsEntry()) {
		t.Errorf("wired = %v, entries = %+v; want gopls in local scope", res.Wired, fake.entries)
	}
	if _, statErr := os.Stat(filepath.Join(wiring.Base, ".mcp.json")); statErr == nil {
		t.Error(".mcp.json was written")
	}
}

func TestWire_Decisions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		seedFile  string
		seedLocal *Entry
		isOwned   bool
		wantCalls []string
		wantWarn  string
	}{
		{"fresh", "", nil, false, []string{"add gopls"}, ""},
		{"unchanged is left", "", new(goplsEntry()), true, nil, ""},
		{
			"ours but different is replaced", "",
			&Entry{Command: "gopls", Args: []string{"old"}}, true,
			[]string{"remove gopls", "add gopls"},
			"",
		},
		{
			"different and unrecorded is the user's", "",
			&Entry{Command: "gopls", Args: []string{"old"}}, false,
			nil, "local scope already defines gopls",
		},
		{
			"a user server in local scope is kept", "",
			&Entry{Command: "mine"}, false, nil, "local scope already defines gopls",
		},
		{
			"a user server in .mcp.json is kept",
			`{"mcpServers": {"gopls": {"command": "mine", "cwd": "/x"}}}`, nil, false, nil,
			".mcp.json already defines gopls",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			wiring, fake := newWiring(t)
			if testCase.seedFile != "" {
				path := filepath.Join(wiring.Base, ".mcp.json")
				if err := os.WriteFile(path, []byte(testCase.seedFile), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			if testCase.seedLocal != nil && testCase.isOwned {
				fake.seedOwned(wiring.Base, "gopls", *testCase.seedLocal)
			}
			if testCase.seedLocal != nil && !testCase.isOwned {
				fake.seed("gopls", *testCase.seedLocal)
			}

			res, err := wiring.Wire(goplsServers())
			if err != nil {
				t.Fatalf("Wire: %v", err)
			}
			if !slices.Equal(fake.calls, testCase.wantCalls) {
				t.Errorf("calls = %v, want %v", fake.calls, testCase.wantCalls)
			}
			joined := strings.Join(res.Warnings, "\n")
			if testCase.wantWarn == "" && joined != "" ||
				!strings.Contains(joined, testCase.wantWarn) {
				t.Errorf("warnings = %q, want %q", res.Warnings, testCase.wantWarn)
			}
		})
	}
}

func TestWire_MigratesOldEntriesAndKeepsTheUsers(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	path := oldInstall(t, wiring.Base, `, "other": {"command": "x"}`)

	res, err := wiring.Wire(goplsServers())
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	raw, readErr := os.ReadFile(path) //nolint:gosec // temp dir.
	if readErr != nil {
		t.Fatalf("read .mcp.json: %v", readErr)
	}
	if strings.Contains(string(raw), "gopls") || !strings.Contains(string(raw), "other") {
		t.Errorf(".mcp.json = %s, want only the user's server", raw)
	}
	if !fake.entries["gopls"].Same(goplsEntry()) || len(res.Notes) != 1 {
		t.Errorf("entries = %+v, notes = %q; want gopls moved in", fake.entries, res.Notes)
	}
}

func TestWire_MigrationDeletesAFileOnlyWeFilled(t *testing.T) {
	t.Parallel()

	wiring, _ := newWiring(t)
	path := oldInstall(t, wiring.Base, "")

	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}

	if _, statErr := os.Stat(path); statErr == nil {
		t.Error(".mcp.json still exists though it held only our entry")
	}
}

func TestWire_PrunesAStaleEntry(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seedOwned(wiring.Base, "dart", Entry{Command: "dart", Args: []string{"mcp-server"}})

	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}

	if _, kept := fake.entries["dart"]; kept {
		t.Errorf("stale dart entry kept: %+v", fake.entries)
	}
}

func TestUnwire_RemovesOnlyOurs(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seedOwned(wiring.Base, "gopls", goplsEntry())
	fake.seed("dart", Entry{Command: "my-dart"})
	fake.seed("lific", Entry{Command: "lific"})

	res := wiring.Unwire()

	if _, kept := fake.entries["gopls"]; kept {
		t.Error("our gopls entry was kept")
	}
	if len(fake.entries) != 2 || len(res.Notes) != 1 {
		t.Errorf(
			"entries = %+v, notes = %q; want the user's two servers left",
			fake.entries,
			res.Notes,
		)
	}
}

func TestUnwire_WithoutClaudeSaysHowToRemoveByHand(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seedOwned(wiring.Base, "gopls", goplsEntry())
	wiring.Claude = nil

	res := wiring.Unwire()

	if len(res.Warnings) != 1 ||
		!strings.Contains(res.Warnings[0], "claude mcp remove --scope local gopls") {
		t.Errorf("warnings = %q, want the by-hand command", res.Warnings)
	}
}

func TestUnwire_KeepsAUserEntryWeNeverWrote(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seed("gopls", goplsEntry())

	wiring.Unwire()

	if _, kept := fake.entries["gopls"]; !kept {
		t.Errorf("a user entry with no record was removed; calls = %v", fake.calls)
	}
}

func TestWire_KeepsAndNeverRemovesAUserVariantOfOurName(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	mine := Entry{Command: "gopls", Args: []string{"mcp", "-logfile=/dev/null"}}
	fake.seed("gopls", mine)

	res, err := wiring.Wire(goplsServers())
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	wiring.Unwire()

	if got := fake.entries["gopls"]; !got.Same(mine) {
		t.Errorf("entry = %+v, want the user's untouched; calls = %v", got, fake.calls)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("warnings = %q, want one", res.Warnings)
	}
}

func TestWire_StaleDropLeavesAUserEntryOfAnotherLanguage(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	mine := Entry{Command: "dart", Args: []string{"mcp-server", "--force-roots"}}
	fake.seed("dart", mine)

	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}

	if got, kept := fake.entries["dart"]; !kept || !got.Same(mine) {
		t.Errorf("entries = %+v, want the user's dart kept; calls = %v", fake.entries, fake.calls)
	}
}

func TestUnwire_RemovesWhatWireAddedAndTheRecord(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}
	if _, err := os.Stat(RecordPath(wiring.Base)); err != nil {
		t.Fatalf("record missing after Wire: %v", err)
	}

	res := wiring.Unwire()

	if len(fake.entries) != 0 || len(res.Notes) != 1 {
		t.Errorf("entries = %+v, notes = %q; want ours removed", fake.entries, res.Notes)
	}
	if _, err := os.Stat(RecordPath(wiring.Base)); err == nil {
		t.Error("record survives Unwire")
	}
}

func TestUnwire_KeepsARecordedEntryTheUserChanged(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}
	changed := Entry{Command: "gopls", Args: []string{"mcp", "-rpc.trace"}}
	fake.seed("gopls", changed)

	res := wiring.Unwire()

	if got := fake.entries["gopls"]; !got.Same(changed) || len(res.Warnings) != 1 {
		t.Errorf("entry = %+v, warnings = %q; want the changed entry kept and a warning",
			got, res.Warnings)
	}
}

func TestWire_TrackerEntryIsWiredRecordedAndUnwired(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	tracker := Tracker(trackername.Names{})
	wiring.Extra = []Named{tracker}

	res, err := wiring.Wire(goplsServers())
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	if !slices.Equal(res.Wired, []string{"gopls", "tracker"}) ||
		!fake.entries["tracker"].Same(tracker.Entry) {
		t.Errorf("wired = %v, entries = %+v; want the tracker wired", res.Wired, fake.entries)
	}
	if _, statErr := os.Stat(filepath.Join(wiring.Base, ".mcp.json")); statErr == nil {
		t.Error(".mcp.json was written")
	}

	wiring.Extra = nil
	if _, err = wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("second Wire: %v", err)
	}
	if _, kept := fake.entries["tracker"]; kept {
		t.Errorf("a tracker the plan dropped was kept: %+v", fake.entries)
	}
}

func TestWire_MovesAnOldTrackerOutOfMCPJSON(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	tracker := Tracker(trackername.Names{})
	wiring.Extra = []Named{tracker}
	path := filepath.Join(wiring.Base, ".mcp.json")
	old := `{"mcpServers": {"tracker": {"type":"http","url":"${TRACKER_URL}/mcp",` +
		`"headers":{"Authorization":"Bearer ${TRACKER_TOKEN}"}}, "other": {"command": "x"}}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if _, err := wiring.Wire(nil); err != nil {
		t.Fatalf("Wire: %v", err)
	}

	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), "tracker") || !fake.entries["tracker"].Same(tracker.Entry) {
		t.Errorf(".mcp.json = %s, entries = %+v; want the tracker moved", raw, fake.entries)
	}
}

func newSiblingWirings(tb testing.TB) (first, second Wiring, fake *fakeClaude) {
	tb.Helper()
	top := tb.TempDir()
	if err := os.MkdirAll(filepath.Join(top, ".git"), 0o750); err != nil {
		tb.Fatalf("git dir: %v", err)
	}
	firstDir, secondDir := filepath.Join(top, "a"), filepath.Join(top, "b")
	for _, dir := range []string{firstDir, secondDir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			tb.Fatalf("mkdir: %v", err)
		}
	}
	fake = newFakeClaude(tb, firstDir)
	first = Wiring{Claude: fake, Base: firstDir, ClaudeJSON: fake.file}
	second = Wiring{Claude: fake, Base: secondDir, ClaudeJSON: fake.file}
	return first, second, fake
}

func TestUnwire_KeepsAnEntryAnotherProjectOfTheRepositoryStillUses(t *testing.T) {
	t.Parallel()

	first, second, fake := newSiblingWirings(t)
	for _, wiring := range []Wiring{first, second} {
		if _, err := wiring.Wire(goplsServers()); err != nil {
			t.Fatalf("Wire: %v", err)
		}
	}

	first.Unwire()
	if _, kept := fake.entries["gopls"]; !kept {
		t.Fatalf("gopls removed while the second project still uses it; calls = %v", fake.calls)
	}
	second.Unwire()

	if _, kept := fake.entries["gopls"]; kept {
		t.Error("gopls kept after the last project was unwired")
	}
}

func TestUnwire_KeepsAHandAddedEntryIdenticalToOurs(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seed("gopls", goplsEntry())

	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}
	wiring.Unwire()

	if _, kept := fake.entries["gopls"]; !kept {
		t.Errorf("the user's own entry was removed; calls = %v", fake.calls)
	}
	if _, err := os.Stat(RecordPath(wiring.Base)); err == nil {
		t.Error("record bookkeeping survives Unwire")
	}
}

func TestUnwire_LeavesAnUnreadableRecordAndTreatsAnIdenticalEntryAsTheUsers(t *testing.T) {
	t.Parallel()

	wiring, fake := newWiring(t)
	fake.seed("gopls", goplsEntry())
	path := RecordPath(wiring.Base)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	res := wiring.Unwire()
	if _, statErr := os.Stat(path); statErr != nil || len(res.Warnings) != 1 {
		t.Errorf(
			"record stat = %v, warnings = %q; want it kept and one warning", statErr, res.Warnings,
		)
	}
	if _, err := wiring.Wire(goplsServers()); err != nil {
		t.Fatalf("Wire: %v", err)
	}
	wiring.Unwire()

	if _, kept := fake.entries["gopls"]; !kept {
		t.Error("an identical entry under a lost record was removed")
	}
}
