package loosedict

import "testing"

func TestHasLooseValue(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		text string
		want bool
	}{
		{"map[int]any", true},
		{"[]map[Key]interface{}", true},
		{"map[[2]int]any", true},
		{"map[string]map[int]any", true},
		{"map[int]anything", false},
		{"map[int]string", false},
		{"map[int][]any", false},
		{"map[any]string", false},
		{"any", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.text, func(t *testing.T) {
			t.Parallel()

			if got := hasLooseValue(testCase.text); got != testCase.want {
				t.Fatalf("hasLooseValue() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestShape_FirstLooseText(t *testing.T) {
	t.Parallel()

	texts := []string{"map[int]any", "map[string]any"}
	testCases := []struct {
		name  string
		shape shape
		texts []string
		want  string
	}{
		{
			"string key keeps naming the finding",
			shape{looseTexts: []string{"map[string]any"}, anyKey: true},
			texts,
			"map[string]any",
		},
		{"other key", shape{anyKey: true}, texts[:1], "map[int]any"},
		{"other key off", shape{}, texts[:1], ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.shape.firstLooseText(testCase.texts); got != testCase.want {
				t.Fatalf("firstLooseText() = %q, want %q", got, testCase.want)
			}
		})
	}
}
