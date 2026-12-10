package projectfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestLanguages_NeutralOnly(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		override    []string
		config      *projectfile.File
		wantOrigin  Origin
		wantNeutral bool
		wantEmpty   bool
	}{
		{
			name:        "none flag drops every language",
			override:    []string{"none"},
			wantOrigin:  OriginFlag,
			wantNeutral: true,
			wantEmpty:   true,
		},
		{
			name:        "none flag is case blind",
			override:    []string{"None"},
			wantOrigin:  OriginFlag,
			wantNeutral: true,
			wantEmpty:   true,
		},
		{
			name:        "exclude that empties the detected set is neutral only",
			config:      &projectfile.File{ExcludeLanguages: []string{"go"}},
			wantOrigin:  OriginDetected,
			wantNeutral: true,
			wantEmpty:   true,
		},
		{name: "plain detection is not neutral", wantOrigin: OriginDetected},
		{name: "a named language is not neutral", override: []string{"go"}, wantOrigin: OriginFlag},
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
			if got.Origin != testCase.wantOrigin || got.NeutralOnly != testCase.wantNeutral ||
				got.Set.Empty() != testCase.wantEmpty {
				t.Errorf("origin %q neutral %v empty %v, want %q %v %v",
					got.Origin, got.NeutralOnly, got.Set.Empty(),
					testCase.wantOrigin, testCase.wantNeutral, testCase.wantEmpty)
			}
		})
	}
}
