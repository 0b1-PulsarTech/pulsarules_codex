package character

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if !slices.Equal(got.extensions, markedExtensions()) {
		t.Fatalf("extensions = %q", got.extensions)
	}
	for _, desc := range []pass.Descriptor{DescribeText(), DescribeTypographic()} {
		if names := desc.ParamNames(); !slices.Equal(names, []string{pass.ParamExtensions}) {
			t.Fatalf("%s params = %q", desc.ID, names)
		}
		if desc.Summary == "" || desc.Severity == "" {
			t.Fatalf("descriptor = %+v", desc)
		}
	}
}
