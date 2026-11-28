package formatdrift

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type checkCase struct {
	name         string
	command      string
	content      string
	timeout      time.Duration
	wantSeverity string
	wantMessage  string
}

func checkCases(t *testing.T) []checkCase {
	t.Helper()
	lister := stub(t, `grep -q BAD "$last" && echo "$last"; exit 0`)
	rewriter := stub(t, `printf 'formatted\n' > "$last"`)
	failing := stub(t, `echo broken >&2; exit 3`)
	slow := stub(t, `sleep 5`)
	deleter := stub(t, `rm "$last"`)
	return []checkCase{
		{
			name:         "listed means drift",
			command:      lister,
			content:      "BAD\n",
			wantSeverity: "error",
			wantMessage:  "would reformat",
		},
		{name: "clean listing", command: lister, content: "fine\n"},
		{
			name:         "in place rewrite means drift",
			command:      rewriter,
			content:      "BAD\n",
			wantSeverity: "error",
			wantMessage:  "would reformat",
		},
		{name: "in place rewrite to same content", command: rewriter, content: "formatted\n"},
		{
			name:         "failing command is info",
			command:      failing,
			content:      "x\n",
			wantSeverity: "info",
			wantMessage:  "broken",
		},
		{
			name:         "formatter that deletes the copy is info",
			command:      deleter,
			content:      "x\n",
			wantSeverity: "info",
			wantMessage:  "read copy",
		},
		{
			name:         "timeout is info",
			command:      slow,
			content:      "x\n",
			timeout:      100 * time.Millisecond,
			wantSeverity: "info",
			wantMessage:  "failed",
		},
	}
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	for _, testCase := range checkCases(t) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			timeout := testCase.timeout
			if timeout == 0 {
				timeout = 10 * time.Second
			}
			work := job{
				path:    "pkg/a.go",
				rel:     "pkg/a.go",
				content: []byte(testCase.content),
				dir:     t.TempDir(),
			}
			got := checkFile(work, [][]string{{testCase.command}}, timeout)
			if testCase.wantSeverity == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Severity.String() != testCase.wantSeverity {
				t.Fatalf("got %v, want one %s finding", got, testCase.wantSeverity)
			}
			if got[0].File != "pkg/a.go" ||
				!strings.Contains(got[0].Message, testCase.wantMessage) {
				t.Fatalf("finding %+v, want message containing %q", got[0], testCase.wantMessage)
			}
		})
	}
}

func TestCheckFile_ModuleContext(t *testing.T) {
	t.Parallel()

	inModule := stub(
		t,
		`[ -f go.mod ] && grep -q '^module acme' go.mod || { echo "$last"; exit 0; }
case "$last" in */internal/a.go) ;; *) echo "$last" ;; esac`,
	)
	testCases := []struct {
		name      string
		mod       []byte
		wantDrift bool
	}{
		{name: "go.mod copied beside the file", mod: []byte("module acme\n\ngo 1.25\n")},
		{name: "no go.mod means no module context", wantDrift: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			work := job{
				path:    "svc/internal/a.go",
				rel:     "internal/a.go",
				mod:     testCase.mod,
				content: []byte("package x\n"),
				dir:     t.TempDir(),
			}
			got := checkFile(work, [][]string{{inModule}}, 10*time.Second)
			if (len(got) == 1) != testCase.wantDrift || len(got) > 1 {
				t.Fatalf("got %v, want drift %v", got, testCase.wantDrift)
			}
		})
	}
}

func TestCheckFile_StageFailures(t *testing.T) {
	t.Parallel()

	noop := stub(t, `exit 0`)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	readonly := t.TempDir()
	if err := os.Chmod(readonly, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	testCases := []struct {
		name string
		work job
		want string
	}{
		{
			name: "copy dir cannot be made",
			work: job{path: "a.go", rel: "a.go", dir: blocker, content: []byte("x")},
			want: "make copy dir",
		},
		{
			name: "go.mod cannot be written",
			work: job{path: "a.go", rel: "a.go", dir: readonly, mod: []byte("module a\n")},
			want: "write go.mod",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if testCase.work.dir == readonly && os.Geteuid() == 0 {
				t.Skip("root ignores directory permissions")
			}
			got := checkFile(testCase.work, [][]string{{noop}}, time.Second)
			if len(got) != 1 || !strings.Contains(got[0].Message, testCase.want) {
				t.Fatalf("got %v, want one finding containing %q", got, testCase.want)
			}
		})
	}
}
