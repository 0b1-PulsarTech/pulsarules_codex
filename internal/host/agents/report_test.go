package agents

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func request(t *testing.T, dir string) Request {
	t.Helper()
	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	return Request{
		Templates: templates,
		Index:     idx,
		Selection: goStyle(),
		Dir:       dir,
		Scope:     ScopeProject,
	}
}

func fileOf(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(raw)
}

func overwrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func holds(lines []string, want string) bool {
	return slices.ContainsFunc(
		lines,
		func(line string) bool { return strings.Contains(line, want) },
	)
}

func TestInstall(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		seed     string
		wantNote string
		wantWarn string
	}{
		{name: "a fresh project", wantNote: "wrote "},
		{name: "a user file", seed: "# mine\n", wantWarn: "kept existing user-authored"},
		{
			name: "broken markers",
			seed: "<!-- pulsarules:project begin -->\n",
			wantWarn: "keep one <!-- pulsarules:project begin --> line and one " +
				"<!-- pulsarules:project end --> line after it, then run install again",
		},
		{
			name: "a file hosts would cut",
			seed: "<!-- pulsarules:project begin -->\n" + strings.Repeat(
				"x\n",
				12000,
			) + "<!-- pulsarules:project end -->\n",
			wantNote: "wrote ",
			wantWarn: "bytes",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			path := filepath.Join(req.Dir, FileName)
			if testCase.seed != "" {
				overwrite(t, path, testCase.seed)
			}
			var rpt report.Report
			if err := Install(req, &rpt); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if testCase.wantNote != "" && !holds(rpt.Notes, testCase.wantNote) {
				t.Errorf("notes = %q, want %q", rpt.Notes, testCase.wantNote)
			}
			if testCase.wantWarn == "" && len(rpt.Warnings) > 0 ||
				testCase.wantWarn != "" && !holds(rpt.Warnings, testCase.wantWarn) {
				t.Errorf("warnings = %q, want %q", rpt.Warnings, testCase.wantWarn)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		section  string
		wantFile bool
		wantNote string
	}{
		{name: "the seed goes with the file", wantNote: "removed "},
		{
			name:     "own text stays",
			section:  "mine\n",
			wantFile: true,
			wantNote: "kept your project section in ",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			path := filepath.Join(req.Dir, FileName)
			var rpt report.Report
			if err := Install(req, &rpt); err != nil {
				t.Fatalf("Install: %v", err)
			}
			const end = "<!-- pulsarules:project end -->"
			overwrite(t, path, strings.Replace(fileOf(t, path), end, testCase.section+end, 1))
			rpt = report.Report{}
			if err := Remove(req.Dir, &rpt); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if !holds(rpt.Notes, testCase.wantNote) || !holds(rpt.Notes, path) {
				t.Errorf("notes = %q, want %q and the path", rpt.Notes, testCase.wantNote)
			}
			if _, err := os.Stat(path); (err == nil) != testCase.wantFile {
				t.Errorf("file present = %t, want %t", err == nil, testCase.wantFile)
			}
			if _, err := os.Stat(path + ownedfile.BackupSuffix); err == nil {
				t.Error("an edit inside the section needs no backup")
			}
		})
	}
}

func TestRemove_BrokenMarkersWarn(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	const broken = "<!-- " + ownedfile.Marker + " -->\n<!-- pulsarules:project end -->\n"
	overwrite(t, path, broken)
	var rpt report.Report
	if err := Remove(dir, &rpt); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if !holds(rpt.Warnings, "line after it, then run uninstall again") {
		t.Errorf("warnings = %q, want the broken markers", rpt.Warnings)
	}
	if got := fileOf(t, path); got != broken {
		t.Errorf("file = %q, want it untouched", got)
	}
}

func TestWrite_SectionsFollowScopeAndLanguage(t *testing.T) {
	t.Parallel()

	goOnly := []string{
		"Effective Go",
		"init()",
		"No `panic`",
		"fmt.Errorf",
		"per-request principal",
	}
	neutral := []string{"No silent error swallowing. Add context and pass the error on."}
	testCases := []struct {
		name     string
		first    []string
		scope    Scope
		want     []string
		wantMiss []string
	}{
		{
			name: "a go project", first: []string{"go"}, scope: ScopeProject,
			want: append(
				[]string{"pulsarules:project begin", "edit only the project section"},
				goOnly...),
			wantMiss: []string{retiredAbout, retiredRun},
		},
		{name: "no go", scope: ScopeProject, want: neutral, wantMiss: goOnly},
		{
			name:  "the global file",
			first: []string{"go"},
			scope: ScopeGlobal,
			want:  append([]string{"do not hand-edit"}, goOnly...),
			wantMiss: []string{
				"pulsarules:project",
				"project section",
				retiredAbout,
				"What this repo is",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			req.Scope, req.Selection.First = testCase.scope, testCase.first
			if _, _, err := Write(req); err != nil {
				t.Fatalf("Write: %v", err)
			}
			got := fileOf(t, filepath.Join(req.Dir, FileName))
			for _, want := range testCase.want {
				if !strings.Contains(got, want) {
					t.Errorf("AGENTS.md missing %q", want)
				}
			}
			for _, miss := range testCase.wantMiss {
				if strings.Contains(got, miss) {
					t.Errorf("AGENTS.md holds %q", miss)
				}
			}
		})
	}
}

func TestInstall_MovesAnOldEditedFileIntoTheSection(t *testing.T) {
	t.Parallel()

	req := request(t, t.TempDir())
	path := filepath.Join(req.Dir, FileName)
	old := string(ownedfile.Stamp([]byte("# AGENTS.md - x\n\n<!-- "+ownedfile.Marker+" -->\n\n"+
		oldFile(oldAbout, oldRun, "")))) + "\n## Deploy\n\nby hand\n"
	overwrite(t, path, old)
	var first, second report.Report
	for _, rpt := range []*report.Report{&first, &second} {
		if err := Install(req, rpt); err != nil {
			t.Fatalf("Install: %v", err)
		}
	}
	if !holds(first.Warnings, path+ownedfile.BackupSuffix) ||
		holds(second.Warnings, "outside the project section") {
		t.Errorf("warnings = %q then %q, want one backup note", first.Warnings, second.Warnings)
	}
	got := fileOf(t, path)
	kept := "<!-- pulsarules:project begin -->\n## Deploy\n\nby hand\n<!-- pulsarules:project end -->"
	if !strings.Contains(got, kept) {
		t.Errorf("AGENTS.md missing %q:\n%s", kept, got)
	}
	if strings.Contains(got, "Go service") {
		t.Error("the old default text survived")
	}
	if backup := fileOf(t, path+ownedfile.BackupSuffix); backup != old {
		t.Errorf("backup = %q, want the old file", backup)
	}
	if _, err := os.Stat(path + ownedfile.BackupSuffix + ".1"); err == nil {
		t.Error("the second install made another backup")
	}
}

func TestInstall_OwnFileAlreadyServesClaude(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		profile      Profile
		wantNotes    int
		wantWarnings int
	}{
		{name: "for claude it is a note", profile: ProfileProject, wantNotes: 1},
		{name: "a full page could not be written", profile: ProfileFull, wantWarnings: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			req.Profile = testCase.profile
			overwrite(t, filepath.Join(req.Dir, FileName), "# mine\n")
			var rpt report.Report
			if err := Install(req, &rpt); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if len(rpt.Notes) != testCase.wantNotes || len(rpt.Warnings) != testCase.wantWarnings {
				t.Errorf("notes = %q, warnings = %q", rpt.Notes, rpt.Warnings)
			}
		})
	}
}

func TestInstall_KeepsThePostureBlock(t *testing.T) {
	t.Parallel()

	region := ownedfile.PostureRegion()
	block := region.Block([]byte("posture\n"))
	testCases := []struct {
		name        string
		isPageFirst bool
	}{
		{name: "the posture comes after the page", isPageFirst: true},
		{name: "the posture comes before the page"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			req.Scope = ScopeGlobal
			path := filepath.Join(req.Dir, FileName)
			var rpt report.Report
			if testCase.isPageFirst {
				if err := Install(req, &rpt); err != nil {
					t.Fatalf("Install: %v", err)
				}
				overwrite(t, path, string(region.Append([]byte(fileOf(t, path)), block)))
			} else {
				overwrite(t, path, string(block))
			}
			for range 2 {
				rpt = report.Report{}
				if err := Install(req, &rpt); err != nil {
					t.Fatalf("Install: %v", err)
				}
				rest, kept, err := region.Cut([]byte(fileOf(t, path)))
				if err != nil || string(kept) != string(block) || !holds(rpt.Notes, "wrote ") {
					t.Fatalf("block = %q (%v), notes = %q, want %q", kept, err, rpt.Notes, block)
				}
				if ownedfile.Edited(rest) || len(rpt.Warnings) > 0 {
					t.Errorf("page edited or warned: %q", rpt.Warnings)
				}
			}
			if err := Remove(req.Dir, &rpt); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if got := fileOf(t, path); got != string(block) {
				t.Errorf("after uninstall = %q, want only the block", got)
			}
		})
	}
}

func TestInstall_BrokenPostureMarkersWarn(t *testing.T) {
	t.Parallel()

	req := request(t, t.TempDir())
	req.Scope = ScopeGlobal
	path := filepath.Join(req.Dir, FileName)
	broken := "<!-- " + ownedfile.Marker + " -->\n" + ownedfile.PostureRegion().Begin + "\n"
	overwrite(t, path, broken)
	var rpt report.Report
	if err := Install(req, &rpt); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !holds(rpt.Warnings, ownedfile.PostureRegion().End) || fileOf(t, path) != broken {
		t.Errorf("warnings = %q, want the posture markers and an untouched file", rpt.Warnings)
	}
}

func TestInstall_ProjectSectionCarriesNoFiller(t *testing.T) {
	t.Parallel()

	const oldSeed = "## What this repo is\n\n" +
		"Describe the project here: what it is, who uses it and where each part lives.\n\n" +
		"## How to run things\n\nList the real build, test and lint commands here.\n"
	changed := strings.Replace(oldSeed, "uses", "Uses", 1)
	testCases := []struct {
		name     string
		section  string
		want     string
		wantNote bool
	}{
		{name: "a new project gets the markers alone", wantNote: true},
		{name: "the intact old text is emptied", section: oldSeed, wantNote: true},
		{name: "one changed letter keeps it all", section: changed, want: changed},
		{name: "the owner's text stays", section: "mine\n", want: "mine\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := request(t, t.TempDir())
			path := filepath.Join(req.Dir, FileName)
			region := keeping(ScopeProject).Region
			var first report.Report
			if err := Install(req, &first); err != nil {
				t.Fatalf("Install: %v", err)
			}
			fresh, _, err := region.Inside([]byte(fileOf(t, path)))
			if err != nil || len(fresh) != 0 || !holds(first.Notes, path+" is empty") {
				t.Fatalf("first install: section = %q, %v, notes = %q", fresh, err, first.Notes)
			}
			page, err := region.Replace([]byte(fileOf(t, path)), []byte(testCase.section))
			if err != nil {
				t.Fatalf("Replace: %v", err)
			}
			overwrite(t, path, string(page))
			var rpt report.Report
			if err = Install(req, &rpt); err != nil {
				t.Fatalf("Install again: %v", err)
			}
			inside, isFound, err := region.Inside([]byte(fileOf(t, path)))
			if err != nil || !isFound || string(inside) != testCase.want {
				t.Errorf("section = %q, %t, %v, want %q", inside, isFound, err, testCase.want)
			}
			if got := holds(
				rpt.Notes,
				"project section of "+path+" is empty",
			); got != testCase.wantNote {
				t.Errorf("notes = %q, want the empty section one: %t", rpt.Notes, testCase.wantNote)
			}
			if _, err = os.Stat(path + ownedfile.BackupSuffix); err == nil {
				t.Error("reinstalling made a backup")
			}
			if err = Remove(req.Dir, &report.Report{}); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			_, err = os.Stat(path)
			if isGone := err != nil; isGone != (testCase.want == "") {
				t.Errorf("removed = %t with section %q", isGone, testCase.want)
			}
		})
	}
}
