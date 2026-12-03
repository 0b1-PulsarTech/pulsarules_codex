package install

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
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
			name: "explicit layout still loads the file once", file: "version: 1\nlayout: foo\n",
			layout: "bogus", wantErr: `unknown profile "bogus"`,
			wantWarn: "ignoring project config",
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
				facts := loadFacts(cmd, cfg, os.Stderr)
				err = applySelectedLayout(cmd, facts.file, testWiring(t).shared.Index, nil)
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

type factsLoadCase struct {
	name    string
	content string
	user    string
	want    projectfile.MCPEntry
	warns   bool
}

func factsLoadCases() []factsLoadCase {
	return []factsLoadCase{
		{name: "no project file"},
		{
			name:    "opted in",
			content: "version: 1\nmcp:\n  tracker: true\n",
			want:    projectfile.MCPEntry{Tracker: true},
		},
		{name: "not opted in", content: "version: 1\npreset: strict\n"},
		{name: "broken file is not an opt-in", content: "version: 1\nmcp: {other: true}\n"},
		{
			name:    "custom names from the project file",
			content: "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			want:    projectfile.MCPEntry{Tracker: true, TrackerServer: new("acme-tracker")},
		},
		{
			name:    "names from the user layer",
			user:    "version: 1\nmcp: {tracker_server: acme-tracker, tracker_url_env: ACME_URL}\n",
			content: "version: 1\nmcp: {tracker: true}\n",
			want: projectfile.MCPEntry{
				Tracker: true, TrackerServer: new("acme-tracker"), TrackerURLEnv: new("ACME_URL"),
			},
		},
		{
			name:    "an unrelated bad user key keeps the project opt-in",
			user:    "version: 1\nbogus_key: true\n",
			content: "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			want:    projectfile.MCPEntry{Tracker: true, TrackerServer: new("acme-tracker")},
			warns:   true,
		},
		{
			name:    "an invalid user server name keeps the project opt-in",
			user:    "version: 1\nmcp: {tracker_server: \"bad name\"}\n",
			content: "version: 1\nmcp: {tracker: true}\n",
			want:    projectfile.MCPEntry{Tracker: true},
			warns:   true,
		},
		{
			name: "a user tracker flag alone is not an opt-in",
			user: "version: 1\nmcp: {tracker: true}\n",
		},
		{
			name:    "a user tracker flag does not opt in a project that did not",
			user:    "version: 1\nmcp: {tracker: true, tracker_server: acme-tracker}\n",
			content: "version: 1\npreset: strict\n",
			want:    projectfile.MCPEntry{TrackerServer: new("acme-tracker")},
		},
		{
			name:    "an invalid name rejects the whole file",
			content: "version: 1\nmcp: {tracker: true, tracker_server: \"a b\"}\n",
		},
	}
}

func TestLoadProjectFile(t *testing.T) {
	t.Parallel()

	for _, testCase := range factsLoadCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, userDir := t.TempDir(), t.TempDir()
			if testCase.content != "" {
				path := filepath.Join(dir, ".pulsarules.yaml")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if testCase.user != "" {
				userFile := filepath.Join(userDir, "pulsarules", "pulsarules.yaml")
				if err := os.MkdirAll(filepath.Dir(userFile), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(userFile, []byte(testCase.user), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var warn bytes.Buffer
			got := entryOf(loadProjectFile(dir, userDir, &warn))
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("loadProjectFile() mcp = %+v, want %+v", got, testCase.want)
			}
			gotWarn := strings.Contains(warn.String(), "user config")
			if gotWarn != testCase.warns {
				t.Errorf("warning = %q, want a user config warning: %v",
					warn.String(), testCase.warns)
			}
		})
	}
}

func TestLoadFacts_LoadsTheProjectFileOnce(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, ".pulsarules.yaml")
	if err := os.WriteFile(path, []byte("version: 1\nmcp:\n  tracker: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig{absBase: dir}
	facts := loadFacts(&Command{}, cfg, &bytes.Buffer{})
	if facts.file == nil || !facts.file.MCP.Tracker {
		t.Fatalf("file = %+v, want the project file with the tracker opt-in", facts.file)
	}
	enabled, _ := trackerConfig(cfg, facts)
	if !enabled {
		t.Error("trackerConfig = false, want the opt-in read from the same load")
	}
}

func TestLoadFacts_GlobalHasNoFile(t *testing.T) {
	t.Parallel()

	cfg := installConfig{absBase: t.TempDir(), global: true}
	facts := loadFacts(&Command{}, cfg, &bytes.Buffer{})
	if facts.file != nil {
		t.Errorf("file = %+v, want none for a global install", facts.file)
	}
	if enabled, _ := trackerConfig(cfg, facts); enabled {
		t.Error("trackerConfig = true for a global install")
	}
}

func TestLoadProjectFile_LabelsEachLayerFault(t *testing.T) {
	t.Parallel()

	dir, userDir := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, projectfile.Name),
		[]byte("version: 1\nlayout: foo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	userFile := filepath.Join(userDir, "pulsarules", "pulsarules.yaml")
	if err := os.MkdirAll(filepath.Dir(userFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userFile, []byte("version: 1\nbogus_key: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	if got := loadProjectFile(dir, userDir, &warn); got != nil {
		t.Errorf("file = %+v, want none when both layers fail", got)
	}
	lines := strings.Split(strings.TrimSuffix(warn.String(), "\n"), "\n")
	testCases := []struct {
		prefix, wantIn, wantNot string
	}{
		{"ignoring user config: ", "bogus_key", "layout"},
		{"ignoring project config: ", "layout", "bogus_key"},
	}
	for _, testCase := range testCases {
		at := slices.IndexFunc(lines, func(line string) bool {
			return strings.HasPrefix(line, testCase.prefix)
		})
		if at < 0 {
			t.Fatalf("stderr = %q, want a line starting %q", warn.String(), testCase.prefix)
		}
		if !strings.Contains(lines[at], testCase.wantIn) ||
			strings.Contains(lines[at], testCase.wantNot) {
			t.Errorf("line = %q, want %q and not %q", lines[at], testCase.wantIn, testCase.wantNot)
		}
	}
}

func TestMCPConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for _, rel := range []string{"svc/a", "svc/b"} {
		if err := os.MkdirAll(filepath.Join(dir, rel), 0o700); err != nil {
			t.Fatal(err)
		}
		text := "module example.test/acme/x\n\ngo 1.22\n"
		if err := os.WriteFile(filepath.Join(dir, rel, "go.mod"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	yaml := "version: 1\nmcp:\n  servers:\n    agent-lsp: {enabled: false}\n"
	file := filepath.Join(dir, projectfile.Name)
	if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := installConfig{absBase: dir}
	settings, modules := mcpConfig(cfg, loadFacts(&Command{}, cfg, &bytes.Buffer{}))
	if !settings["agent-lsp"].Disabled {
		t.Errorf("settings = %+v, want agent-lsp disabled", settings)
	}
	if want := []string{"svc/a", "svc/b"}; !slices.Equal(modules, want) {
		t.Errorf("modules = %v, want %v", modules, want)
	}
	global := installConfig{absBase: dir, global: true}
	settings, modules = mcpConfig(global, loadFacts(&Command{}, global, &bytes.Buffer{}))
	if settings != nil || modules != nil {
		t.Errorf("a global install got settings %+v and modules %v", settings, modules)
	}
}
