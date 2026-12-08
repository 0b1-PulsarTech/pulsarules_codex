package mirror

import (
	"slices"
	"testing"
)

func TestEmbedTarget(t *testing.T) {
	t.Parallel()

	small := side("acme/run.go", "AdvanceInput", "id", "node")
	big := side("acme/run.go", "ParkInput", "id", "node", "at")
	twin := side("acme/run.go", "TwinInput", "id", "node")
	apart := side("acme/other/run.go", "ParkInput", "id", "node", "at")
	testCases := []struct {
		name  string
		sides []Side
		want  []string
		ok    bool
	}{
		{"one subset", []Side{small, big}, []string{"ParkInput"}, true},
		{
			"subset of one only",
			[]Side{small, big, side("acme/run.go", "Other", "id", "zzz")},
			nil,
			false,
		},
		{"equal shapes", []Side{small, twin}, nil, false},
		{"another directory", []Side{small, apart}, nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			at, got, ok := EmbedTarget(testCase.sides)
			if ok != testCase.ok || (ok && (at != 0 || !slices.Equal(got, testCase.want))) {
				t.Fatalf("EmbedTarget = (%d, %v, %v)", at, got, ok)
			}
		})
	}
}
