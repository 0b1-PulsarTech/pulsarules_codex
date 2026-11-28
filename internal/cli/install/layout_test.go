package install

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestPrintProfiles(t *testing.T) {
	t.Parallel()

	const header = "Available layout profiles (press Enter to skip):\n"
	testCases := []struct {
		name     string
		profiles []knowledge.Profile
		want     string
	}{
		{
			name:     "benign profile is byte-identical",
			profiles: []knowledge.Profile{{ID: "p1", Axis: "arch", Description: "Layered."}},
			want:     header + "  p1 [arch] - Layered.\n",
		},
		{
			name: "forged fields stay on one line",
			profiles: []knowledge.Profile{
				{ID: "a\n[ERROR] i", Axis: "b\n[ERROR] x", Description: "c\n[ERROR] d"},
			},
			want: header + `  a\n[ERROR] i [b\n[ERROR] x] - c\n[ERROR] d` + "\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			printProfiles(&out, testCase.profiles)
			if out.String() != testCase.want {
				t.Errorf("output = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}

func TestPromptLayout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		input        string
		noProfiles   bool
		want         string
		wantPrompted bool
	}{
		{name: "picks a profile", input: "monorepo\n", want: "monorepo", wantPrompted: true},
		{name: "enter skips", input: "\n", want: "", wantPrompted: true},
		{name: "eof skips", input: "", want: "", wantPrompted: true},
		{name: "no profiles never prompts", input: "monorepo\n", noProfiles: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := testWiring(t).shared.Index
			if testCase.noProfiles {
				idx.Profiles = nil
			}
			var out strings.Builder
			console := newPrompter(strings.NewReader(testCase.input), &out)
			if got := promptLayout(idx, console); got != testCase.want {
				t.Errorf("layout = %q, want %q", got, testCase.want)
			}
			if prompted := out.Len() > 0; prompted != testCase.wantPrompted {
				t.Fatalf(
					"prompted = %v, want %v (out %q)",
					prompted,
					testCase.wantPrompted,
					out.String(),
				)
			}
			if !testCase.wantPrompted {
				return
			}
			for _, want := range []string{"Available layout profiles", idx.Profiles[0].ID, "layout> "} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output %q lacks %q", out.String(), want)
				}
			}
		})
	}
}

func profileIndex(ids ...string) *knowledge.Index {
	idx := &knowledge.Index{}
	for _, id := range ids {
		idx.Profiles = append(idx.Profiles, knowledge.Profile{ID: id})
	}
	return idx
}

func TestProfileIDs(t *testing.T) {
	t.Parallel()

	both := profileIndex("go-service", "strict")
	testCases := []struct {
		name   string
		layout string
		file   *projectfile.File
		idx    *knowledge.Index
		want   []string
	}{
		{
			name: "layout and strict preset", layout: "go-service",
			file: &projectfile.File{Preset: "strict"}, idx: both,
			want: []string{"go-service", "strict"},
		},
		{
			name: "layout alone", layout: "go-service",
			file: &projectfile.File{}, idx: both, want: []string{"go-service"},
		},
		{
			name: "explicit layout is kept so the unknown id is reported", layout: "bogus",
			file: &projectfile.File{}, idx: profileIndex(), want: []string{"bogus"},
		},
		{
			name: "strict preset without a layout", file: &projectfile.File{Preset: "strict"},
			idx: both, want: []string{"strict"},
		},
		{
			name: "strict preset without a strict profile",
			file: &projectfile.File{Preset: "strict"},
			idx:  profileIndex("go-service"),
		},
		{
			name: "no project file", layout: "go-service", idx: both, want: []string{"go-service"},
		},
		{
			name: "strict is not listed twice", layout: "strict",
			file: &projectfile.File{Preset: "strict"}, idx: both, want: []string{"strict"},
		},
		{name: "nothing selected", file: &projectfile.File{}, idx: both},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := profileIDs(testCase.layout, testCase.file, testCase.idx)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("profileIDs() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFileLayout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file *projectfile.File
		idx  *knowledge.Index
		want string
	}{
		{
			"profile exists",
			&projectfile.File{Layout: "go-service"},
			profileIndex("go-service"),
			"go-service",
		},
		{"profile missing", &projectfile.File{Layout: "go-service"}, profileIndex(), ""},
		{"no layout in the file", &projectfile.File{}, profileIndex("go-service"), ""},
		{"no file", nil, profileIndex("go-service"), ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := fileLayout(testCase.file, testCase.idx); got != testCase.want {
				t.Fatalf("fileLayout() = %q, want %q", got, testCase.want)
			}
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestApplySelectedLayout(t *testing.T) {
	testCases := []struct {
		name     string
		file     string
		layout   string
		global   bool
		wantErr  string
		wantWarn string
	}{
		{name: "no project file"},
		{
			name: "valid file without an installable profile",
			file: "version: 1\nlayout: go-service\n",
		},
		{
			name: "invalid file only warns", file: "version: 1\nlayout: foo\n",
			wantWarn: `ignoring project config: .pulsarules.yaml: layout: unknown layout "foo"`,
		},
		{
			name: "explicit layout never reads the file", file: "version: 1\nlayout: foo\n",
			layout: "bogus", wantErr: `unknown profile "bogus"`,
		},
		{
			name:   "global install ignores the file",
			file:   "version: 1\nlayout: foo\n",
			global: true,
		},
		{name: "explicit unknown profile", layout: "bogus", wantErr: `unknown profile "bogus"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			if testCase.file != "" {
				path := filepath.Join(dir, projectfile.Name)
				if err := os.WriteFile(path, []byte(testCase.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := &Command{layout: testCase.layout}
			cfg := installConfig{absBase: dir, global: testCase.global}
			var err error
			_, stderr := captureStreams(t, func() {
				err = applySelectedLayout(cmd, cfg, testWiring(t).shared.Index, nil)
			})
			errText := ""
			if err != nil {
				errText = err.Error()
			}
			assertFragment(t, "error", errText, testCase.wantErr)
			assertFragment(t, "stderr", strings.TrimSuffix(stderr, "\n"), testCase.wantWarn)
			if strings.Contains(strings.TrimSuffix(stderr, "\n"), "\n") {
				t.Errorf("stderr = %q, want at most one line", stderr)
			}
		})
	}
}

func assertFragment(t *testing.T, what, got, want string) {
	t.Helper()

	if want == "" && got != "" {
		t.Errorf("%s = %q, want empty", what, got)
	}
	if want != "" && !strings.Contains(got, want) {
		t.Errorf("%s = %q, want containing %q", what, got, want)
	}
}

func TestTrackerMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		global  bool
		want    bool
	}{
		{name: "no project file"},
		{name: "opted in", content: "version: 1\nmcp:\n  tracker: true\n", want: true},
		{name: "not opted in", content: "version: 1\npreset: strict\n"},
		{
			name:    "global scope ignores the file",
			content: "version: 1\nmcp: {tracker: true}\n",
			global:  true,
		},
		{name: "broken file is not an opt-in", content: "version: 1\nmcp: {other: true}\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if testCase.content != "" {
				path := filepath.Join(dir, ".pulsarules.yaml")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := installConfig{absBase: dir, global: testCase.global}
			if got := trackerMCP(cfg); got != testCase.want {
				t.Errorf("trackerMCP() = %v, want %v", got, testCase.want)
			}
		})
	}
}
