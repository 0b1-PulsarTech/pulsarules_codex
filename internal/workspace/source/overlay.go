package source

import "path/filepath"

type overlayProvider struct {
	Provider
	root     string
	contents map[string][]byte
}

//nolint:ireturn // factory constructor returns interface
func NewOverlayProvider(base Provider, root string, contents map[string][]byte) Provider {
	return &overlayProvider{Provider: base, root: root, contents: contents}
}

func (provider *overlayProvider) Read(path string) ([]byte, bool) {
	rel := path
	if filepath.IsAbs(rel) {
		var err error
		if rel, err = filepath.Rel(provider.root, rel); err != nil {
			return nil, false
		}
	}
	if content, ok := provider.contents[filepath.ToSlash(filepath.Clean(rel))]; ok {
		return content, true
	}
	return provider.Provider.Read(path)
}
