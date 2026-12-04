package hook

import (
	"strings"
	"testing"
)

func TestDispatchPostEdit_RoutesTSJSAndPython(t *testing.T) {
	t.Parallel()

	skillsDir := t.TempDir()
	for _, id := range []string{"ts-style", "ts-testing", "py-style", "py-testing"} {
		installSkillFixture(t, skillsDir, id)
	}
	testCases := []struct {
		filePath string
		want     string
	}{
		{"src/x.ts", "- ts-style"},
		{"src/X.tsx", "- ts-style"},
		{"src/x.js", "- ts-style"},
		{"src/x.test.ts", "- ts-testing"},
		{"app/x.py", "- py-style"},
		{"app/x_test.py", "- py-testing"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.filePath, func(t *testing.T) {
			t.Parallel()
			disp, out := dispatchCapture(Deps{Index: preEditIndex(t), SkillsDir: skillsDir})
			_ = disp.Dispatch(
				"post-edit",
				postEditPayload(t, testCase.filePath, uniqueSessionID(t)),
			)
			ctx := extractContext(t, out.String())
			if !strings.Contains(ctx, testCase.want) {
				t.Errorf("post-edit %s: output %q, want %q", testCase.filePath, ctx, testCase.want)
			}
			if strings.Contains(ctx, "go build") {
				t.Errorf("post-edit %s names Go commands:\n%s", testCase.filePath, ctx)
			}
		})
	}
}
