package projectfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestLanguages_EmptiedSet(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		override   []string
		config     *projectfile.File
		wantOrigin Origin
		wantEmpty  bool
	}{
		{
			name:       "none flag drops every language",
			override:   []string{"none"},
			wantOrigin: OriginFlag,
			wantEmpty:  true,
		},
		{
			name:       "none flag is case blind",
			override:   []string{"None"},
			wantOrigin: OriginFlag,
			wantEmpty:  true,
		},
		{
			name:       "exclude that empties the detected set empties the set",
			config:     &projectfile.File{ExcludeLanguages: []string{"go"}},
			wantOrigin: OriginDetected,
			wantEmpty:  true,
		},
		{name: "plain detection is kept", wantOrigin: OriginDetected},
		{name: "a named language is kept", override: []string{"go"}, wantOrigin: OriginFlag},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := New(Inputs{
				Root: goProject(t), Config: testCase.config, Override: testCase.override,
			})
			got, err := res.Languages()
			if err != nil {
				t.Fatalf("Languages() = %v", err)
			}
			if got.Origin != testCase.wantOrigin || got.Set.Empty() != testCase.wantEmpty {
				t.Errorf("origin %q empty %v, want %q %v",
					got.Origin, got.Set.Empty(), testCase.wantOrigin, testCase.wantEmpty)
			}
		})
	}
}
