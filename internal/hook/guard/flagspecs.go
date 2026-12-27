package guard

func valuedFlags(names ...string) map[string]int {
	flags := make(map[string]int, len(names))
	for _, name := range names {
		flags[name] = 1
	}
	return flags
}

func grepFlags() flagSpec {
	return flagSpec{
		valued: "ABCDdefm",
		long: valuedFlags(
			"--after-context", "--before-context", "--context", "--max-count", "--label",
			"--binary-files", "--devices", "--directories", "--regexp", "--file",
			"--include", "--exclude", "--exclude-dir", "--exclude-from", "--group-separator",
		),
		scripts: []string{"-e", "-f", "--regexp", "--file"},
		globs:   []string{"--include"},
	}
}

func rgFlags() flagSpec {
	return flagSpec{
		valued: "ABCEMTdefgjmrt",
		long: valuedFlags(
			"--after-context", "--before-context", "--context", "--max-count", "--max-columns",
			"--max-depth", "--max-filesize", "--encoding", "--engine", "--ignore-file", "--pre",
			"--pre-glob", "--replace", "--sort", "--sortr", "--threads", "--type", "--type-not",
			"--type-add", "--type-clear", "--color", "--colors", "--context-separator",
			"--path-separator", "--regexp", "--file", "--glob", "--iglob",
			"--field-match-separator", "--field-context-separator",
		),
		scripts: []string{"-e", "-f", "--regexp", "--file"},
		globs:   []string{"-g", "--glob", "--iglob"},
	}
}

func agFlags() flagSpec {
	return flagSpec{
		valued: "ABCGWmp",
		long: valuedFlags(
			"--after", "--before", "--context", "--depth", "--file-search-regex", "--ignore",
			"--ignore-dir", "--max-count", "--pager", "--path-to-ignore", "--width", "--workers",
		),
		globs: []string{"-G", "--file-search-regex"},
	}
}

func sedFlags() flagSpec {
	return flagSpec{
		valued:  "efl",
		long:    valuedFlags("--expression", "--file", "--line-length"),
		scripts: []string{"-e", "-f", "--expression", "--file"},
	}
}

func awkFlags() flagSpec {
	return flagSpec{
		valued:  "Ffv",
		long:    valuedFlags("--field-separator", "--assign", "--file"),
		scripts: []string{"-f", "--file"},
	}
}

func diffFlags() flagSpec {
	return flagSpec{
		valued: "FIUCWXxDS",
		long: valuedFlags(
			"--exclude", "--exclude-from", "--ignore-matching-lines", "--show-function-line",
			"--label", "--width",
		),
	}
}

func jqFlags() flagSpec {
	return flagSpec{
		valued: "Lf",
		long: map[string]int{
			"--arg": 2, "--argjson": 2, "--slurpfile": 2, "--rawfile": 2,
			"--from-file": 1, "--indent": 1, "--library-path": 1,
		},
		scripts: []string{"-f", "--from-file"},
		sources: []string{"--slurpfile", "--rawfile"},
	}
}

func yqFlags() flagSpec {
	return flagSpec{
		valued: "Iop",
		long: map[string]int{
			"--arg": 2, "--argjson": 2,
			"--indent": 1, "--input-format": 1, "--output-format": 1, "--from-file": 1,
			"--expression": 1,
		},
		scripts: []string{"--from-file", "--expression"},
	}
}
