package findings

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type unreadProvider struct {
	files map[string]*syntax.File
	fail  error
}

func (unreadProvider) Languages() []language.ID {
	return []language.ID{language.Dart, language.Python}
}

func (provider unreadProvider) Summarize(
	context.Context, syntax.Corpus,
) (map[string]*syntax.File, error) {
	return provider.files, provider.fail
}

func unreadUnits(provider unreadProvider, paths ...string) *syntax.Cache {
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{Path: path})
	}
	return syntax.NewCache([]syntax.Provider{provider}, syntax.Corpus{
		Sources: sources,
		Read:    func(string) ([]byte, bool) { return nil, true },
	})
}

func TestUnread(t *testing.T) {
	t.Parallel()

	read := func(paths ...string) map[string]*syntax.File {
		files := map[string]*syntax.File{}
		for _, path := range paths {
			files[path] = &syntax.File{Path: path}
		}
		return files
	}
	missingSDK := &exec.Error{Name: "dart", Err: exec.ErrNotFound}
	testCases := []struct {
		name     string
		provider unreadProvider
		paths    []string
		want     []string
	}{
		{
			name:     "a provider that fails is named with its reason",
			provider: unreadProvider{fail: errors.New("dart helper run:\n  signal: killed")},
			paths:    []string{"a.dart", "b.dart"},
			want: []string{
				"2 dart files could not be read: dart helper run: signal: killed",
			},
		},
		{
			name:  "a silent provider leaves every file unread",
			paths: []string{"a.dart"},
			want:  []string{"1 dart files could not be read: not summarised"},
		},
		{
			name:     "a partial answer names only what is missing",
			provider: unreadProvider{files: read("a.dart")},
			paths:    []string{"a.dart", "b.dart", "c.py"},
			want: []string{
				"1 dart files could not be read: not summarised",
				"1 python files could not be read: not summarised",
			},
		},
		{
			name:     "a long reason is clipped",
			provider: unreadProvider{fail: errors.New(strings.Repeat("\u00e9", 300))},
			paths:    []string{"a.dart"},
			want: []string{
				"1 dart files could not be read: " + strings.Repeat("\u00e9", 120),
			},
		},
		{
			name:     "a missing SDK is left to its own report",
			provider: unreadProvider{fail: missingSDK},
			paths:    []string{"a.dart"},
		},
		{
			name:     "a complete answer leaves nothing",
			provider: unreadProvider{files: read("a.dart")},
			paths:    []string{"a.dart"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			units := unreadUnits(testCase.provider, testCase.paths...)
			units.Get(testCase.paths[0])
			got := Unread(units)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Unread() = %q, want %q", got, testCase.want)
			}
		})
	}
	t.Run("a run with no cache has nothing unread", func(t *testing.T) {
		t.Parallel()

		if got := Unread(nil); got != nil {
			t.Errorf("Unread(nil) = %q, want none", got)
		}
	})
}
