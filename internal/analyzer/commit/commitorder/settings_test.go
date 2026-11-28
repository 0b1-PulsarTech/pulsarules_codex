package commitorder

import (
	"slices"
	"testing"
)

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != "commit-order" || got.Rule != "commits" ||
		!slices.Equal(got.Params, []string{"automation", "range"}) {
		t.Fatalf("Describe() = %+v", got)
	}
}
