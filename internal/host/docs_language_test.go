package host

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func hasLine(lines []string, part string) bool {
	return slices.ContainsFunc(
		lines,
		func(line string) bool { return strings.Contains(line, part) },
	)
}

func assertFlag(tb testing.TB, what string, got, want bool) {
	tb.Helper()

	if got != want {
		tb.Errorf("%s = %v, want %v", what, got, want)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestInstallSkills_DropsLanguageDeselected(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                 string
		second               []string
		languages            detect.Set
		prune, wantDart      bool
		wantPruned, wantHint bool
	}{
		{
			name:       "a configured go reinstall removes the dart skill it no longer selects",
			second:     []string{"go-style"},
			languages:  detect.NewSet(language.Go),
			prune:      true,
			wantDart:   false,
			wantPruned: true,
		},
		{
			name:      "a skill named explicitly stays even when its language is absent",
			second:    []string{"go-style", "dart-style"},
			languages: detect.NewSet(language.Go),
			prune:     true,
			wantDart:  true,
		},
		{
			name:      "a global reinstall with every language removes nothing",
			second:    []string{"go-style"},
			languages: detect.NewSet(detect.All()...),
			prune:     true,
			wantDart:  true,
		},
		{
			name:      "a detected set keeps the skill and says what a configured set would drop",
			second:    []string{"go-style"},
			languages: detect.NewSet(language.Go),
			wantDart:  true,
			wantHint:  true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			dest := filepath.Join(base, ".claude", "skills")
			first := newTestContext(t, base, []string{"go-style", "dart-style"})
			if err := installSkills(first, dest, &Report{}); err != nil {
				t.Fatalf("first install: %v", err)
			}
			second := newTestContext(t, base, testCase.second)
			second.Languages = testCase.languages
			second.PruneLanguages = testCase.prune
			var report Report
			if err := installSkills(second, dest, &report); err != nil {
				t.Fatalf("second install: %v", err)
			}
			skill := filepath.Join(dest, "dart-style", "SKILL.md")
			assertFlag(t, "dart-style present", fileExists(skill), testCase.wantDart)
			assertFlag(t, "pruned note", hasLine(report.Notes, "pruned:"), testCase.wantPruned)
			hint := hasLine(report.Warnings, "dart-style") &&
				hasLine(report.Warnings, "--languages")
			assertFlag(t, "hint", hint, testCase.wantHint)
		})
	}
}

func TestCursorRules_PruneLanguageDeselected(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		prune    bool
		wantDart bool
		wantHint bool
	}{
		{name: "a configured set removes the dart rule", prune: true},
		{name: "a detected set keeps it and hints", wantDart: true, wantHint: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			first := newTestContext(t, base, []string{"go-style", "dart-style"})
			if err := writeCursorRules(first, &Report{}); err != nil {
				t.Fatalf("first write: %v", err)
			}
			second := newTestContext(t, base, []string{"go-style"})
			second.Languages = detect.NewSet(language.Go)
			second.PruneLanguages = testCase.prune
			var report Report
			if err := writeCursorRules(second, &report); err != nil {
				t.Fatalf("second write: %v", err)
			}
			if got := fileExists(
				filepath.Join(base, ".cursor", "rules", "dart-style.mdc"),
			); got != testCase.wantDart {
				t.Errorf("dart-style.mdc present = %v, want %v", got, testCase.wantDart)
			}
			if got := hasLine(report.Warnings, "dart-style"); got != testCase.wantHint {
				t.Errorf("hint = %v, want %v; warnings %v", got, testCase.wantHint, report.Warnings)
			}
		})
	}
}

func TestPruneVendored_UnsureKeepsUnservedSkills(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		isKept bool
	}{
		{name: "an unsure run keeps the language server skill", isKept: true},
		{name: "a sure run removes it"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dest := t.TempDir()
			doc := filepath.Join(dest, "gopls-navigation", skillKind().docName)
			if err := os.MkdirAll(filepath.Dir(doc), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(doc, []byte(ownedfile.Marker), 0o600); err != nil {
				t.Fatal(err)
			}
			ctx := newTestContext(t, t.TempDir(), nil)
			ctx.KeepUnserved = testCase.isKept
			if err := pruneVendored(ctx, dest, &Report{}); err != nil {
				t.Fatalf("pruneVendored: %v", err)
			}
			_, err := os.Stat(doc)
			if got := err == nil; got != testCase.isKept {
				t.Errorf("kept = %t, want %t", got, testCase.isKept)
			}
		})
	}
}
