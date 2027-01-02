package governance

import (
	"log/slog"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestSession_WithSummaries(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	testCases := []struct {
		name  string
		limit summarycache.Limit
		want  []language.ID
	}{
		{"off caches nothing", summarycache.LimitOff, nil},
		{"every parser but go and sql", summarycache.LimitDefault, []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Rust,
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			store := summarycache.Open(testCase.limit, slog.New(slog.DiscardHandler))
			sess := (&Session{providers: defaultProviders}).WithSummaries(store)
			var got []language.ID
			for _, provider := range sess.providers() {
				if _, isPlain := provider.(summarycache.KeyedProvider); isPlain {
					continue
				}
				if !slices.Contains(
					[]language.ID{language.Go, language.SQL},
					provider.Languages()[0],
				) {
					got = append(got, provider.Languages()...)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("cached languages = %v, want %v", got, testCase.want)
			}
		})
	}
}
