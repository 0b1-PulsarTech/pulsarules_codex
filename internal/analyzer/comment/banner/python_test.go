package banner

import "testing"

func TestTopOfFile_Python(t *testing.T) {
	t.Parallel()

	runLanguageCases(t, []languageCase{
		flagged("hash banner", "app/main.py", "# Entry point.\nimport os\n", 1),
		flagged(
			"banner after a hashbang",
			"app/run.py",
			"#!/usr/bin/env python3\n# Runner.\nx = 1\n",
			2,
		),
		flagged("banner after a pragma", "app/lint.py", "# ruff: noqa\n# Helpers.\nx = 1\n", 2),
		clean("starts with code", "app/main.py", "import os\n# why\nx = 1\n"),
		clean("hashbang only", "app/run.py", "#!/usr/bin/env python3\nx = 1\n"),
		clean("coding cookie", "app/enc.py", "# -*- coding: utf-8 -*-\nx = 1\n"),
		clean("ruff pragma", "app/lint.py", "# ruff: noqa\nx = 1\n"),
		clean("mypy pragma", "app/typed.py", "# mypy: ignore-errors\nx = 1\n"),
		clean("type ignore", "app/typed.py", "# type: ignore\nx = 1\n"),
		clean("docstring is not a comment", "app/doc.py", "\"\"\"Helpers.\"\"\"\nx = 1\n"),
	})
}
