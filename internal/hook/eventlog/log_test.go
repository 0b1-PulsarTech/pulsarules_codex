package eventlog

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLog_AppendRead(t *testing.T) {
	t.Parallel()

	first := Event{Kind: KindEdit, Language: "go", Lines: 12}
	second := Event{Kind: KindFinding, Language: "go", Rule: "file-size", Skill: "go-style"}
	testCases := []struct {
		name   string
		agent  string
		append [][]Event
		want   []Event
	}{
		{name: "missing log is empty"},
		{
			name:   "events keep their order",
			append: [][]Event{{first}, {second}},
			want:   []Event{first, second},
		},
		{
			name:   "one batch",
			agent:  "sub-1",
			append: [][]Event{{first, second}},
			want:   []Event{first, second},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			log := Log{Dir: t.TempDir()}
			for _, batch := range testCase.append {
				if err := log.Append("s1", testCase.agent, batch...); err != nil {
					t.Fatalf("Append() error = %v", err)
				}
			}
			if got := log.Read("s1", testCase.agent); !slices.Equal(got, testCase.want) {
				t.Fatalf("Read() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestLog_AppendSeparatesAgentsAndSessions(t *testing.T) {
	t.Parallel()

	log := Log{Dir: t.TempDir()}
	edit := Event{Kind: KindEdit, Language: "go", Lines: 1}
	for _, target := range [][2]string{{"s1", ""}, {"s1", "agent-a"}, {"s2", ""}} {
		if err := log.Append(target[0], target[1], edit); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}
	if got := len(log.Logs("")); got != 3 {
		t.Fatalf("Logs(all) = %d logs, want 3", got)
	}
	if got := len(log.Logs("s1")); got != 2 {
		t.Fatalf("Logs(s1) = %d logs, want 2", got)
	}
}

func TestLog_AppendRotatesAtTheCap(t *testing.T) {
	t.Parallel()

	const limit, total = 200, 60
	dir := t.TempDir()
	log := Log{Dir: dir, MaxBytes: limit}
	for index := range total {
		if err := log.Append(
			"s1",
			"",
			Event{Kind: KindEdit, Language: "go", Lines: index + 1},
		); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}
	got := log.Read("s1", "")
	if len(got) == 0 || len(got) >= total {
		t.Fatalf("Read() kept %d events, want some but fewer than %d", len(got), total)
	}
	if last := got[len(got)-1]; last.Lines != total {
		t.Fatalf("last event = %+v, want the newest", last)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		stat, statErr := entry.Info()
		if statErr != nil || stat.Size() > 2*limit {
			t.Fatalf(
				"%s is %d bytes (%v), want at most %d",
				entry.Name(),
				stat.Size(),
				statErr,
				2*limit,
			)
		}
	}
}

func TestLog_ReadSkipsCorruptLines(t *testing.T) {
	t.Parallel()

	log := Log{Dir: t.TempDir()}
	body := "{\"kind\":\"edit\",\"language\":\"go\",\"lines\":3}\nnot json\n"
	if err := os.WriteFile(log.Path("s1", ""), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	want := []Event{{Kind: KindEdit, Language: "go", Lines: 3}}
	if got := log.Read("s1", ""); !slices.Equal(got, want) {
		t.Fatalf("Read() = %+v, want %+v", got, want)
	}
}

func TestLog_PathStaysInTheDirectory(t *testing.T) {
	t.Parallel()

	log := Log{Dir: "/state"}
	path := log.Path("s1", "agent/../x")
	if filepath.Dir(path) != "/state" || !strings.HasPrefix(filepath.Base(path), Prefix) {
		t.Fatalf("Path() = %q, want a %s file directly under /state", path, Prefix)
	}
	if Key("") != "main" {
		t.Fatalf("Key(\"\") = %q, want main", Key(""))
	}
}

func TestLog_PruneRemovesOldFiles(t *testing.T) {
	t.Parallel()

	log := Log{Dir: t.TempDir()}
	edit := Event{Kind: KindEdit, Language: "go", Lines: 1}
	for _, session := range []string{"old", "fresh"} {
		if err := log.Append(session, "", edit); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}
	const week = 7 * 24 * time.Hour
	aged := time.Now().Add(-2 * week)
	for _, path := range []string{log.Path("old", ""), log.Path("old", "") + rotatedSuffix} {
		if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, aged, aged); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Prune(week); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if got := len(log.Read("old", "")); got != 0 {
		t.Fatalf("old session kept %d events, want 0", got)
	}
	if got := len(log.Read("fresh", "")); got != 1 {
		t.Fatalf("fresh session has %d events, want 1", got)
	}
}
