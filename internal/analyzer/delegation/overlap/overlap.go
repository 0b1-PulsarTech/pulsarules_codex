package overlap

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func overlaps() map[string]string {
	return map[string]string{
		// Complexity: one IR analyzer reports three measurements, so each pairs with its own kind.
		"golangci-lint/cyclop":  "complexity:cyclomatic",
		"golangci-lint/gocyclo": "complexity:cyclomatic",
		"golangci-lint/funlen":  "complexity:lines",
		"ruff/c901":             "complexity:cyclomatic",
		"ruff/plr0913":          "complexity:params",
		// Early return and useless else are control-flow shapes we already judge.
		"golangci-lint/nestif":               "control-flow",
		"ruff/ret505":                        "control-flow",
		"biome-lint/nouselesselse":           "control-flow",
		"ruff/a001":                          "shadowing",
		"ruff/a002":                          "shadowing",
		"ruff/a003":                          "shadowing",
		"biome-lint/noshadowrestrictednames": "shadowing",
		// Printing and banned calls: stray-output and forbidden-call own the policy.
		"ruff/t201":            "stray-output",
		"biome-lint/noconsole": "stray-output",
		// govet bundles many checks, so only its shadow messages pair.
		"golangci-lint/govet:shadow": "shadowing",
		// Import ordering follows our three-group rule, not the formatter's.
		"golangci-lint/gci":       "import-groups",
		"golangci-lint/goimports": "import-groups",
		"ruff/i001":               "import-groups",
		// A swallowed error, a built log message and a skipped certificate check.
		"ruff/e722":   "swallowed-error",
		"ruff/ble001": "swallowed-error",
		"ruff/s110":   "swallowed-error",
		"ruff/s112":   "swallowed-error",
		"ruff/g001":   "interpolated-log",
		"ruff/g002":   "interpolated-log",
		"ruff/g003":   "interpolated-log",
		"ruff/g004":   "interpolated-log",
		"ruff/s323":   "tls-verify-off",
		"ruff/s501":   "tls-verify-off",
		// Escape hatches from the type system.
		"biome-lint/noexplicitany": "type-escape",
		"ruff/ann401":              "type-escape",
		// One-rule linters with an IR twin that reads the same defect.
		"golangci-lint/mnd":              "magic-number",
		"golangci-lint/gochecknoglobals": "package-level-var",
		"ruff/e741":                      "single-letter-name",
		"ruff/fbt001":                    "flag-parameter",
		"ruff/fbt002":                    "flag-parameter",
	}
}

type spot struct {
	file string
	line int
	rule string
}

func Drop(found []finding.Finding) []finding.Finding {
	table := overlaps()
	held := make(map[spot]bool, len(found))
	for _, hit := range found {
		if hit.Tool == "" && hit.File != "" && hit.Line > 0 {
			held[spot{hit.File, hit.Line, ruleOf(hit)}] = true
		}
	}
	kept := make([]finding.Finding, 0, len(found))
	loudest := make(map[spot]finding.Severity)
	for _, hit := range found {
		twin, paired := table[linterOf(hit)]
		place := spot{hit.File, hit.Line, twin}
		if hit.Tool != "" && paired && hit.Line > 0 && held[place] {
			loudest[place] = max(loudest[place], hit.Severity)
			continue
		}
		kept = append(kept, hit)
	}
	for index, hit := range kept {
		if hit.Tool == "" {
			if loud, recorded := loudest[spot{hit.File, hit.Line, ruleOf(hit)}]; recorded {
				kept[index].Severity = max(hit.Severity, loud)
			}
		}
	}
	return kept
}

func linterOf(hit finding.Finding) string {
	const govet = "golangci-lint/govet"
	if hit.AnalyzerID == govet && strings.HasPrefix(hit.Message, "shadow: ") {
		return govet + ":shadow"
	}
	return hit.AnalyzerID
}

func ruleOf(hit finding.Finding) string {
	head, _, _ := strings.Cut(hit.AnalyzerID, "/")
	if head != "complexity" {
		return head
	}
	switch {
	case strings.Contains(hit.Message, " cyclomatic complexity "):
		return head + ":cyclomatic"
	case strings.Contains(hit.Message, " lines, max "):
		return head + ":lines"
	case strings.Contains(hit.Message, " parameters, max "):
		return head + ":params"
	}
	return head
}
