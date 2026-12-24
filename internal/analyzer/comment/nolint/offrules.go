package nolint

import (
	"path"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/nolint/jsrules"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func unproven(string) string { return "" }

func rulesTurnedOff(
	files source.Provider, projectDir string, lang language.ID, filePath string,
) jsrules.Lookup {
	var configs []string
	var decode func(candidate string, raw []byte) (map[string]bool, bool)
	switch lang {
	case language.Dart:
		configs = []string{"analysis_options.yaml"}
		decode = func(candidate string, raw []byte) (map[string]bool, bool) {
			return dartOff(projectDir, candidate, raw), true
		}
	case language.Python:
		configs, decode = []string{".ruff.toml", "ruff.toml", "pyproject.toml"}, ruffOff
	}
	if files == nil || decode == nil {
		return unproven
	}
	for dir := path.Dir(filePath); ; dir = path.Dir(dir) {
		for _, name := range configs {
			candidate := path.Join(dir, name)
			raw, found := files.Read(candidate)
			if !found {
				continue
			}
			if names, isConfig := decode(candidate, raw); isConfig {
				return func(rule string) string {
					if names[rule] {
						return candidate
					}
					return ""
				}
			}
		}
		if dir == "." || dir == "/" {
			return unproven
		}
	}
}

type ruffLists struct {
	Ignore       []string `toml:"ignore"`
	ExtendIgnore []string `toml:"extend-ignore"`
}

type ruffTable struct {
	ruffLists
	Lint ruffLists `toml:"lint"`
}

func ruffOff(candidate string, raw []byte) (map[string]bool, bool) {
	var doc struct {
		Tool struct {
			Ruff *ruffTable `toml:"ruff"`
		} `toml:"tool"`
	}
	table := &ruffTable{}
	var err error
	if path.Base(candidate) == "pyproject.toml" {
		_, err = toml.Decode(string(raw), &doc)
		table = doc.Tool.Ruff
	} else {
		_, err = toml.Decode(string(raw), table)
	}
	if err != nil || table == nil {
		return nil, false
	}
	ignore, extend := table.Ignore, table.ExtendIgnore
	// A list under [lint] replaces the deprecated top-level one.
	if table.Lint.Ignore != nil {
		ignore = table.Lint.Ignore
	}
	if table.Lint.ExtendIgnore != nil {
		extend = table.Lint.ExtendIgnore
	}
	off := map[string]bool{}
	for _, list := range [][]string{ignore, extend} {
		for _, code := range list {
			// Exact codes only: ruff prefix selectors do not map onto code prefixes.
			off[strings.TrimSpace(code)] = true
		}
	}
	return off, true
}

func suppressedRules(lang language.ID, body string) (directive string, rules []string) {
	segment := strings.TrimSpace(body)
	var prefixes []string
	switch lang {
	case language.TypeScript, language.JavaScript, language.Svelte:
		return jsSuppression(body)
	case language.Dart:
		prefixes = []string{"ignore_for_file:", "ignore:"}
	case language.Python:
		prefixes = []string{"noqa:"}
		for part := range strings.SplitSeq(body, "#") {
			if part = strings.TrimSpace(part); strings.HasPrefix(part, "noqa:") {
				segment = part
				break
			}
		}
	}
	for _, prefix := range prefixes {
		list, found := strings.CutPrefix(segment, prefix)
		if !found {
			continue
		}
		for item := range strings.SplitSeq(list, ",") {
			words := strings.Fields(item)
			if len(words) == 0 {
				continue
			}
			rules = append(rules, words[0])
			// Ruff also takes codes split by spaces; other words are prose.
			for _, word := range words[1:] {
				if lang != language.Python || !isRuleCode(word) {
					break
				}
				rules = append(rules, word)
			}
		}
		return strings.TrimSuffix(strings.TrimSuffix(prefix, ":"), "_for_file"), rules
	}
	return "", nil
}

func isRuleCode(word string) bool {
	return word[0] >= 'A' && word[0] <= 'Z' && word[len(word)-1] >= '0' && word[len(word)-1] <= '9'
}
