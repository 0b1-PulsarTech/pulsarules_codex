package version

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/textline"
)

func (analyzer *Analyzer) pubspec(file string, src []byte) []finding.Finding {
	var doc struct {
		Environment map[string]yaml.Node `yaml:"environment"`
	}
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return analyzer.unparsable(file, err)
	}
	var findings []finding.Finding
	for _, key := range []string{"sdk", "flutter"} {
		node, ok := doc.Environment[key]
		if !ok || !pinsNonZeroPatch(node.Value) {
			continue
		}
		findings = append(findings, analyzer.pinned(
			file, node.Line, fmt.Sprintf("%s constraint %s", key, node.Value),
		))
	}
	return findings
}

func (analyzer *Analyzer) packageJSON(file string, src []byte) []finding.Finding {
	var doc struct {
		Engines map[string]string `json:"engines"`
		Volta   json.RawMessage   `json:"volta"`
	}
	if err := json.Unmarshal(src, &doc); err != nil {
		return analyzer.unparsable(file, err)
	}
	var findings []finding.Finding
	for _, name := range slices.Sorted(maps.Keys(doc.Engines)) {
		if !pinsPatch(doc.Engines[name]) {
			continue
		}
		findings = append(findings, analyzer.pinned(
			file, textline.After(src, `"engines"`, `"`+name+`"`),
			fmt.Sprintf("engines %s %s", name, doc.Engines[name]),
		))
	}
	if doc.Volta != nil {
		findings = append(findings, analyzer.reporter.At(
			file, textline.After(src, `"volta"`), "volta block pins a toolchain",
			"delete the volta block and upgrade the installed Node instead",
		))
	}
	return findings
}

func (analyzer *Analyzer) pyproject(file string, src []byte) []finding.Finding {
	var doc struct {
		Project struct {
			RequiresPython string `toml:"requires-python"`
		} `toml:"project"`
	}
	if _, err := toml.Decode(string(src), &doc); err != nil {
		return analyzer.unparsable(file, err)
	}
	if !pinsPatch(doc.Project.RequiresPython) {
		return nil
	}
	return []finding.Finding{analyzer.pinned(
		file, textline.After(src, "requires-python"), "requires-python "+doc.Project.RequiresPython,
	)}
}

func (analyzer *Analyzer) pinned(file string, line int, what string) finding.Finding {
	return analyzer.reporter.At(
		file, line, what+" pins a patch version",
		"write the minor version only and upgrade the installed toolchain instead",
	)
}

func (analyzer *Analyzer) unparsable(file string, err error) []finding.Finding {
	return []finding.Finding{analyzer.reporter.At(file, 0, file+" cannot be parsed", err.Error())}
}
