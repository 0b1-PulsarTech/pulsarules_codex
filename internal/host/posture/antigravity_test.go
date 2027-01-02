package posture

import "testing"

func TestReader_Antigravity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		body string
		want bool
	}{
		{name: "memory", file: ".gemini/GEMINI.md", body: text, want: true},
		{
			name: "a rule that is always on",
			file: ".gemini/config/rules/a.md",
			body: "---\ntrigger: always_on\n---\n" + text,
			want: true,
		},
		{
			name: "a rule that is not",
			file: ".gemini/config/rules/a.md",
			body: "---\ntrigger: manual\n---\n" + text,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{testCase.file: testCase.body}
			if got := presentFor(t, HostAntigravity, files); got != testCase.want {
				t.Errorf("present = %t, want %t", got, testCase.want)
			}
		})
	}
}
