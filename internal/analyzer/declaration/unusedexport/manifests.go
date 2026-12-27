package unusedexport

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func isFetchable(_ string, content []byte) verdict {
	host, _, _ := strings.Cut(gomod.ModulePath(content), "/")
	if host != "" && !strings.Contains(host, ".") {
		return unpublished
	}
	return published
}

func isPublishedNode(_ string, content []byte) verdict {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(content, &doc); err != nil {
		return published
	}
	if _, isNamed := doc["name"]; !isNamed {
		return unnamed
	}
	if string(doc["private"]) == "true" {
		return unpublished
	}
	// npm init writes main into every package, so main alone says nothing.
	for _, key := range []string{"exports", "types", "typings", "module", "publishConfig"} {
		if _, isSet := doc[key]; isSet {
			return published
		}
	}
	return unpublished
}

func isPublishedPython(_ string, content []byte) verdict {
	var doc struct {
		Project struct {
			Name string            `toml:"name"`
			URLs map[string]string `toml:"urls"`
		} `toml:"project"`
	}
	if err := toml.Unmarshal(content, &doc); err != nil {
		return published
	}
	if doc.Project.Name == "" {
		return unnamed
	}
	// An application also carries build-system and classifiers; only a package index shows the URLs.
	if len(doc.Project.URLs) > 0 {
		return published
	}
	return unpublished
}

func (libs *libraries) isPublishedDart(dir string, content []byte) verdict {
	var doc struct {
		PublishTo    string               `yaml:"publish_to"`
		Dependencies map[string]yaml.Node `yaml:"dependencies"`
	}
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return published
	}
	if doc.PublishTo == "none" || hasPathDependency(doc.Dependencies) {
		return unpublished
	}
	if _, isApp := libs.sources.Read(path.Join(dir, "lib", "main.dart")); isApp {
		return unpublished
	}
	return published
}

func hasPathDependency(dependencies map[string]yaml.Node) bool {
	for _, dependency := range dependencies {
		if dependency.Kind != yaml.MappingNode {
			continue
		}
		for idx := 0; idx+1 < len(dependency.Content); idx += 2 {
			if dependency.Content[idx].Value == "path" {
				return true
			}
		}
	}
	return false
}
