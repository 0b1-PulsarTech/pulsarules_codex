package nolint

import (
	"path"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type offRules struct {
	path  string
	names map[string]bool
}

func rulesTurnedOff(
	files source.Provider, projectDir string, lang language.ID, filePath string,
) offRules {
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
		return offRules{}
	}
	for dir := path.Dir(filePath); ; dir = path.Dir(dir) {
		for _, name := range configs {
			candidate := path.Join(dir, name)
			raw, found := files.Read(candidate)
			if !found {
				continue
			}
			if names, isConfig := decode(candidate, raw); isConfig {
				return offRules{path: candidate, names: names}
			}
		}
		if dir == "." || dir == "/" {
			return offRules{}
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
	off := map[string]bool{}
	for _, list := range [][]string{
		table.Ignore, table.ExtendIgnore, table.Lint.Ignore, table.Lint.ExtendIgnore,
	} {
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
			if words := strings.Fields(item); len(words) > 0 {
				rules = append(rules, words[0])
			}
		}
		return strings.TrimSuffix(strings.TrimSuffix(prefix, ":"), "_for_file"), rules
	}
	return "", nil
}
