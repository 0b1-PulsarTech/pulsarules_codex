package pyfacts

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func pythonFixCaughtCases() []pythonFixCase {
	return []pythonFixCase{
		{
			name: "conversion code in catch is not caught",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as e:",
				"        if str(e.status_code) == \"404\":",
				"            pass",
			},
			want: []syntax.ErrorText{{Line: 5, Source: "e.status_code", Text: "404"}},
		},
		{
			name: "conversion of caught name sets Caught",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as e:",
				"        if str(e) == \"not found\":",
				"            pass",
			},
			want: []syntax.ErrorText{{Line: 5, Source: "e", Caught: true, Text: "not found"}},
		},
		{
			name: "message chain in catch stays caught",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as e:",
				"        if e.status.message == \"404\":",
				"            pass",
			},
			want: []syntax.ErrorText{
				{Line: 5, Source: "e.status", Caught: true, Text: "404"},
			},
		},
		{
			name: "conversion code alias in catch stays not caught",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as e:",
				"        code = str(e.status_code)",
				"        if code == \"404\":",
				"            pass",
			},
			want: []syntax.ErrorText{{Line: 6, Source: "e.status_code", Text: "404"}},
		},
		{
			name: "nested function parameter hides caught name",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as e:",
				"        def inner(e):",
				"            return e.message == \"not found\"",
			},
			want: []syntax.ErrorText{{Line: 6, Source: "e", Text: "not found"}},
		},
		{
			name: "two catches each own alias are both tested",
			lines: []string{
				"def run():",
				"    try:",
				"        work()",
				"    except Exception as err:",
				"        msg = str(err)",
				"        if msg == \"not found\":",
				"            pass",
				"    try:",
				"        work()",
				"    except Exception as err:",
				"        msg = str(err)",
				"        if msg == \"missing\":",
				"            pass",
			},
			want: []syntax.ErrorText{
				{Line: 6, Source: "err", Caught: true, Text: "not found"},
				{Line: 12, Source: "err", Caught: true, Text: "missing"},
			},
		},
	}
}
