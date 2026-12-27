package ruffprofile

import (
	"iter"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func Args(root string, files iter.Seq[string]) []string {
	// A flag outranks the project's ignore list, so a project with its own ruff config keeps it.
	if hasConfig(root, files) {
		return nil
	}
	rules := []string{
		"B006", "B904", "TRY002",
		"ANN001", "ANN201", "ANN401", "ARG001", "ARG002", "RUF006", "PGH003", "PGH004",
		"S105", "S106", "S107", "S108", "S113", "S323", "S324", "S501", "S602", "S605", "S608",
	}
	// Ruff selects these by default, and swallowed-error accepts the reason they still report.
	owned := []string{"BLE001", "S110", "S112"}
	tests := []string{"test_*.py", "*_test.py", "conftest.py"}
	families := []string{"S", "ANN", "ARG"}
	args := []string{
		"--extend-select=" + strings.Join(rules, ","),
		"--ignore=" + strings.Join(owned, ","),
		// Without this, RUF100 calls a suppression of an ignored code unused.
		`--config=lint.external=["` + strings.Join(owned, `","`) + `"]`,
	}
	for _, pattern := range tests {
		for _, family := range families {
			args = append(args, "--extend-per-file-ignores="+pattern+":"+family)
		}
	}
	return args
}

func hasConfig(root string, files iter.Seq[string]) bool {
	for file := range files {
		switch path.Base(file) {
		case "ruff.toml", ".ruff.toml":
			return true
		case "pyproject.toml":
			//nolint:gosec // G304: a listed file of the project being checked.
			text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
			if err != nil || strings.Contains(string(text), "[tool.ruff") {
				return true
			}
		}
	}
	return false
}
