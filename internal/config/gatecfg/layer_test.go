package gatecfg

import (
	"maps"
	"slices"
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

func TestEntry_OverlaidKeepsEveryLayerEnv(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		base, private []string
		want          []LayerEnv
	}{
		{name: "no layer sets one"},
		{
			name: "both layers are kept in order",
			base: []string{"A=1"}, private: []string{"A=2"},
			want: []LayerEnv{
				{Layer: LayerUser, Env: []string{"A=1"}},
				{Layer: LayerPrivate, Env: []string{"A=2"}},
			},
		},
		{
			name:    "a single layer stays alone",
			private: []string{"A=2"},
			want:    []LayerEnv{{Layer: LayerPrivate, Env: []string{"A=2"}}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base, private := Entry{Env: testCase.base}, Entry{Env: testCase.private}
			base.MarkLayer(LayerUser)
			private.MarkLayer(LayerPrivate)

			got := base.Overlaid(private).LayerEnvs

			same := func(left, right LayerEnv) bool {
				return left.Layer == right.Layer && slices.Equal(left.Env, right.Env)
			}
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Errorf("LayerEnvs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestEntry_OverlaidKeepsEveryLayerDisable(t *testing.T) {
	t.Parallel()

	base := Entry{Disable: []Disabled{{ID: "go-lint", Reason: "user"}}}
	private := Entry{Disable: []Disabled{{ID: "go-build", Reason: "private"}}}
	base.MarkLayer(LayerUser)
	private.MarkLayer(LayerPrivate)

	got := base.Overlaid(private).Disable

	want := []Disabled{
		{ID: "go-lint", Reason: "user", Layer: LayerUser},
		{ID: "go-build", Reason: "private", Layer: LayerPrivate},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Disable = %+v, want %+v", got, want)
	}
}
