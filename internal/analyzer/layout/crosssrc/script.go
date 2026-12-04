package crosssrc

import (
	"encoding/json"
	"path"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func defaultExtensions() []string {
	return []string{".dart", ".ts", ".tsx", ".mts", ".js", ".jsx", ".mjs", ".svelte", ".py"}
}

func isScript(lang language.ID) bool {
	return slices.Contains(
		[]language.ID{language.TypeScript, language.JavaScript, language.Svelte, language.Python},
		lang,
	)
}

func scriptInternalOf(lang language.ID, uri string) (string, bool) {
	if lang == language.Python {
		return pythonInternalOf(uri)
	}
	segments := strings.Split(uri, "/")
	if strings.HasPrefix(uri, "@") && len(segments) > 1 {
		segments = append([]string{segments[0] + "/" + segments[1]}, segments[2:]...)
	}
	if len(segments) < 2 || strings.HasPrefix(uri, ".") {
		return "", false
	}
	// A Node package exposes its entry point, so a deep import into src or internal bypasses it.
	return segments[0], segments[1] == "src" || segments[1] == "internal"
}

func (space workspace) relativeInternal(file, uri string) (string, bool) {
	resolved := path.Join(path.Dir(file), uri)
	owner, dir := space.ownerDir(resolved)
	if owner == "" {
		return "", false
	}
	inside := resolved
	if dir != "." {
		inside = strings.TrimPrefix(resolved, dir+"/")
	}
	head, _, _ := strings.Cut(inside, "/")
	return owner, head == "src" || head == "internal"
}

func pythonInternalOf(module string) (string, bool) {
	if strings.HasPrefix(module, ".") {
		return "", false
	}
	segments := strings.Split(module, ".")
	for _, segment := range segments[1:] {
		isDunder := strings.HasPrefix(segment, "__")
		if segment == "internal" || (strings.HasPrefix(segment, "_") && !isDunder) {
			return pythonName(segments[0]), true
		}
	}
	return pythonName(segments[0]), false
}

func pythonName(name string) string {
	return strings.NewReplacer("-", "_", ".", "_").Replace(strings.ToLower(name))
}

func discoverScript(files source.Provider, space workspace) {
	files.Walk(func(file, _ string) bool {
		name := ""
		switch path.Base(file) {
		case "package.json":
			name = nodePackageName(files, file)
		case "pyproject.toml":
			name = pythonPackageName(files, file)
		}
		if name != "" {
			space.packages[name] = true
			space.owners[path.Dir(file)] = name
		}
		return true
	})
}

func nodePackageName(files source.Provider, file string) string {
	body, ok := files.Read(file)
	var doc struct {
		Name string `json:"name"`
	}
	if !ok || json.Unmarshal(body, &doc) != nil {
		return ""
	}
	return doc.Name
}

func pythonPackageName(files source.Provider, file string) string {
	body, ok := files.Read(file)
	var doc struct {
		Project struct {
			Name string `toml:"name"`
		} `toml:"project"`
	}
	if !ok {
		return ""
	}
	if _, err := toml.Decode(string(body), &doc); err != nil {
		return ""
	}
	return pythonName(doc.Project.Name)
}
