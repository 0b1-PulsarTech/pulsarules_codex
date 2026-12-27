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
		{
			"importlib metadata is not a loader",
			map[string]string{
				"plug/disk.py": lone,
				"app.py":       "from importlib.metadata import version\n",
			},
			flagged,
		},
		{
			"importlib resources is not a loader",
			map[string]string{"plug/disk.py": lone, "app.py": "import importlib.resources\n"},
			flagged,
		},
		{
			"pkgutil alone is not a loader",
			map[string]string{"plug/disk.py": lone, "app.py": "import pkgutil\n"},
			flagged,
		},
	})
}

func TestAnalyze_PythonLoaders(t *testing.T) {
	t.Parallel()

	const lone = "def lone():\n    return 1\n"
	runExemptionCases(t, []exemptionCase{
		{
			"import_module loads by path",
			map[string]string{"plug/disk.py": lone, "app.py": "import_module('plug.disk')\n"},
			nil,
		},
		{
			"spec_from_file_location loads by path",
			map[string]string{
				"plug/disk.py": lone,
				"app.py":       "spec_from_file_location('disk', 'plug/disk.py')\n",
			},
			nil,
		},
		{
			"SourceFileLoader loads by path",
			map[string]string{
				"plug/disk.py": lone,
				"app.py":       "SourceFileLoader('disk', 'plug/disk.py')\n",
			},
			nil,
		},
		{
			"iter_modules loads by path",
			map[string]string{"plug/disk.py": lone, "app.py": "iter_modules(['plug'])\n"},
			nil,
		},
		{
			"walk_packages loads by path",
			map[string]string{"plug/disk.py": lone, "app.py": "walk_packages(['plug'])\n"},
			nil,
		},
		{
			"run_path loads by path",
			map[string]string{"plug/disk.py": lone, "app.py": "run_path('plug/disk.py')\n"},
			nil,
		},
		{
			"__import__ loads by path",
			map[string]string{"plug/disk.py": lone, "app.py": "__import__('plug.disk')\n"},
			nil,
		},
	})
}
