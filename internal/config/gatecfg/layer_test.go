package gatecfg

import (
	"maps"
	"testing"
)

func TestEntry_MarkLayer(t *testing.T) {
	t.Parallel()

	reruns, isRequired := 2, true
	testCases := []struct {
		name  string
		entry Entry
		want  map[Key]Layer
	}{
		{name: "an empty block sets nothing", want: map[Key]Layer{}},
		{
			name: "every printed setting is recorded",
			entry: Entry{
				Target: "trunk", Parallel: 2, Runner: "task", Leak: "off", Validate: "on",
				Targets:     map[string]string{"test": "test"},
				FlakeReruns: &reruns,
				Governance:  GovernanceEntry{FailOn: "error", RequireTools: &isRequired},
				Merge:       MergeEntry{Strategy: "merge", RemoveWorktree: &isRequired},
			},
			want: map[Key]Layer{
				KeyTarget: LayerPrivate, KeyParallel: LayerPrivate, KeyRunner: LayerPrivate,
				"targets.test": LayerPrivate, KeyLeak: LayerPrivate, KeyValidate: LayerPrivate,
				KeyFailOn: LayerPrivate, KeyRequireTools: LayerPrivate,
				KeyStrategy: LayerPrivate, KeyRemoveWorktree: LayerPrivate,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			entry := testCase.entry
			entry.MarkLayer(LayerPrivate)
			if !maps.Equal(entry.Layers, testCase.want) {
				t.Errorf("Layers = %v, want %v", entry.Layers, testCase.want)
			}
		})
	}
}

func TestEntry_OverlaidKeepsTheWinningLayer(t *testing.T) {
	t.Parallel()

	base := Entry{
		Target: "main", Parallel: 4,
		Steps: Steps{{ID: "go-test", Kind: "test"}, {ID: "vet", Kind: "build"}},
	}
	private := Entry{Parallel: 2, Steps: Steps{{ID: "go-test", Kind: "test"}}}
	base.MarkLayer(LayerProject)
	private.MarkLayer(LayerPrivate)

	got := base.Overlaid(private)

	want := map[Key]Layer{KeyTarget: LayerProject, KeyParallel: LayerPrivate}
	if !maps.Equal(got.Layers, want) {
		t.Errorf("Layers = %v, want %v", got.Layers, want)
	}
	layers := map[string]Layer{}
	for _, step := range got.Steps {
		layers[step.ID] = step.Layer
	}
	wantSteps := map[string]Layer{"go-test": LayerPrivate, "vet": LayerProject}
	if !maps.Equal(layers, wantSteps) {
		t.Errorf("step layers = %v, want %v", layers, wantSteps)
	}
}
