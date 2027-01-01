package source

import "path/filepath"

type reportingProvider struct {
	Provider
	root   string
	missed func(rel string)
}

//nolint:ireturn // factory constructor returns interface
func NewReportingProvider(base Provider, root string, missed func(rel string)) Provider {
	// Every reader of project files passes here, so none can skip a file in silence.
	return &reportingProvider{Provider: base, root: root, missed: missed}
}

func (provider *reportingProvider) Read(path string) ([]byte, bool) {
	content, ok := provider.Provider.Read(path)
	if ok {
		return content, true
	}
	rel := path
	if filepath.IsAbs(rel) {
		var err error
		if rel, err = filepath.Rel(provider.root, rel); err != nil {
			return nil, false
		}
	}
	provider.missed(filepath.ToSlash(rel))
	return nil, false
}
