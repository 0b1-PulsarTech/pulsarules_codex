package nolint

import (
	"encoding/json"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/budget"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type dartOptions struct {
	Include  any `yaml:"include"`
	Analyzer struct {
		Errors map[string]string `yaml:"errors"`
	} `yaml:"analyzer"`
	Linter struct {
		Rules any `yaml:"rules"`
	} `yaml:"linter"`
}

type dartRules struct {
	packages             map[string]string
	visiting             map[string]bool
	lintOff, errorIgnore map[string]bool
}

func dartOff(projectDir, configPath string, raw []byte) map[string]bool {
	rules := &dartRules{
		packages: dartPackages(projectDir, path.Dir(configPath)),
		visiting: map[string]bool{},
		lintOff:  map[string]bool{}, errorIgnore: map[string]bool{},
	}
	rules.apply(filepath.Join(projectDir, configPath), raw)
	off := map[string]bool{}
	for _, list := range []map[string]bool{rules.lintOff, rules.errorIgnore} {
		for name, isOff := range list {
			off[name] = off[name] || isOff
		}
	}
	return off
}

func (rules *dartRules) apply(file string, raw []byte) {
	var options dartOptions
	if safeyaml.Unmarshal(raw, &options) != nil {
		return
	}
	rules.visiting[file] = true
	defer delete(rules.visiting, file)
	for _, include := range stringList(options.Include) {
		rules.follow(file, include)
	}
	// Local settings win over the included ones; a listed rule is on.
	switch declared := options.Linter.Rules.(type) {
	case map[string]any:
		for name, isOn := range declared {
			rules.lintOff[name] = isOn == false
		}
	default:
		for _, name := range stringList(declared) {
			rules.lintOff[name] = false
		}
	}
	for name, level := range options.Analyzer.Errors {
		rules.errorIgnore[name] = level == "ignore"
	}
}

func (rules *dartRules) follow(from, include string) {
	target := filepath.Join(filepath.Dir(from), include)
	if name, rest, isPackage := strings.Cut(
		strings.TrimPrefix(include, "package:"),
		"/",
	); isPackage &&
		strings.HasPrefix(include, "package:") {
		target = ""
		if root, known := rules.packages[name]; known {
			target = filepath.Join(root, rest)
		}
	}
	if rules.visiting[target] {
		return
	}
	raw, isRead := readRegular(target)
	if !isRead {
		// What cannot be read may turn an earlier setting back on.
		clear(rules.lintOff)
		clear(rules.errorIgnore)
		return
	}
	rules.apply(target, raw)
}

func stringList(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case []any:
		var list []string
		for _, item := range typed {
			if text, isText := item.(string); isText {
				list = append(list, text)
			}
		}
		return list
	}
	return nil
}

func dartPackages(projectDir, dir string) map[string]string {
	for ; ; dir = path.Dir(dir) {
		toolDir := filepath.Join(projectDir, dir, ".dart_tool")
		raw, isRead := readRegular(filepath.Join(toolDir, "package_config.json"))
		if isRead {
			return packageRoots(toolDir, raw)
		}
		if dir == "." || dir == "/" {
			return nil
		}
	}
}

func packageRoots(toolDir string, raw []byte) map[string]string {
	var config struct {
		Packages []struct {
			Name       string `json:"name"`
			RootURI    string `json:"rootUri"`
			PackageURI string `json:"packageUri"`
		} `json:"packages"`
	}
	if json.Unmarshal(raw, &config) != nil {
		return nil
	}
	roots := map[string]string{}
	for _, pkg := range config.Packages {
		location, err := url.Parse(pkg.RootURI)
		if err != nil {
			continue
		}
		root := filepath.FromSlash(location.Path)
		if location.Scheme != "file" {
			root = filepath.Join(toolDir, root)
		}
		roots[pkg.Name] = filepath.Join(root, pkg.PackageURI)
	}
	return roots
}

func readRegular(file string) ([]byte, bool) {
	// The analyzed tree picks these paths, so no pipe, device or huge file is read.
	raw, err := disk.ReadBounded(file, budget.MaxFileBytes)
	return raw, err == nil && len(raw) <= budget.MaxFileBytes
}
