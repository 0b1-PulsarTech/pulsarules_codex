package unusedexport

import (
	"testing"
)

func TestAnalyze_PythonModuleLoading(t *testing.T) {
	t.Parallel()

	const lone = "def lone():\n    return 1\n"
	const loader = "import importlib\nimportlib.import_module(name)\n"
	flagged := []string{"plug/disk.py:1"}
	runExemptionCases(t, []exemptionCase{
		{"loaded by path", map[string]string{"plug/disk.py": lone, "app.py": loader}, nil},
		{
			"module named only in a string",
			map[string]string{"plug/disk.py": lone, "app.py": loader + "label = 'disk'\n"},
			nil,
		},
		{
			"module imported by name",
			map[string]string{
				"plug/disk.py": lone,
				"app.py":       loader + "from plug import (\n    disk,\n)\n",
			},
			flagged,
		},
		{"no loader in the repository", map[string]string{"plug/disk.py": lone}, flagged},
	})
}
