package config

import "testing"

func TestPresetRank(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		preset string
		want   int
	}{
		{name: "minimal is the loosest", preset: PresetMinimal, want: 0},
		{name: "recommended is the middle", preset: PresetRecommended, want: 1},
		{name: "strict is the tightest", preset: PresetStrict, want: 2},
		{name: "no preset reads as recommended", preset: "", want: 1},
		{name: "an unknown preset reads as recommended", preset: "custom", want: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := PresetRank(testCase.preset); got != testCase.want {
				t.Fatalf("PresetRank(%q) = %d, want %d", testCase.preset, got, testCase.want)
			}
		})
	}
}
