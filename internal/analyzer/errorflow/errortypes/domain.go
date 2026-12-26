package errortypes

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func DomainNames(files []*syntax.File, root string) map[string]bool {
	parents := make(map[string][]string)
	for _, file := range files {
		for _, class := range file.Classes {
			parents[class.Name] = append(parents[class.Name], class.Supers...)
		}
	}
	names := map[string]bool{root: true}
	for grew := true; grew; {
		grew = false
		for name, supers := range parents {
			if names[name] || !AnyIn(names, supers) {
				continue
			}
			names[name] = true
			grew = true
		}
	}
	return names
}

func AnyIn(names map[string]bool, candidates []string) bool {
	for _, candidate := range candidates {
		if names[candidate] {
			return true
		}
	}
	return false
}
