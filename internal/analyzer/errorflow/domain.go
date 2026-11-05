package errorflow

func domainNames(files []scoped, root string) map[string]bool {
	parents := make(map[string][]string)
	for _, item := range files {
		for _, class := range item.file.Classes {
			parents[class.Name] = append(parents[class.Name], class.Supers...)
		}
	}
	names := map[string]bool{root: true}
	for grew := true; grew; {
		grew = false
		for name, supers := range parents {
			if names[name] || !anyIn(names, supers) {
				continue
			}
			names[name] = true
			grew = true
		}
	}
	return names
}

func anyIn(names map[string]bool, candidates []string) bool {
	for _, candidate := range candidates {
		if names[candidate] {
			return true
		}
	}
	return false
}
