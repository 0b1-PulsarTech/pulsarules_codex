package language

import "testing"

func TestScanComments_GoRawStrings(t *testing.T) {
	t.Parallel()

	for _, testCase := range []scanCase{
		{
			"go raw string ends at a backslash",
			"go",
			"var dir = `C:\\dir\\`\n// the old code\n",
			1,
		},
		{
			"go raw string ends at a slash backslash",
			"go",
			"var sep = `/\\` // the old code\n// it used to work\n",
			2,
		},
		{
			"go raw string hides a comment inside it",
			"go",
			"var text = `a\n// the old code\n`\n",
			0,
		},
		{
			"go interpreted string keeps its escapes",
			"go",
			"var text = \"a\\\" // the old code\"\n",
			0,
		},
		{
			"typescript template literal keeps its escapes",
			"ts",
			"const text = `a\\` // the old code`;\n",
			0,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			runComments(t, testCase)
		})
	}
}
