package derived

import "path"

type Link struct {
	Sources []string
	Outputs []string
}

type Result struct {
	Sources map[string]bool
	Outputs map[string]bool
}

func Resolve(files []string, links []Link) Result {
	present := make(map[string]bool, len(files))
	for _, file := range files {
		present[file] = true
	}
	got := Result{Sources: map[string]bool{}, Outputs: map[string]bool{}}
	var live []Link
	for _, link := range links {
		sources, outputs := within(link.Sources, present), within(link.Outputs, present)
		if len(sources) == 0 || len(outputs) == 0 {
			continue
		}
		for _, source := range sources {
			got.Sources[source] = true
		}
		live = append(live, Link{Sources: sources, Outputs: outputs})
	}
	for _, link := range live {
		for _, output := range link.Outputs {
			// A hand-edited source cannot hide behind an output glob that also matches it.
			if !got.Sources[output] {
				got.Outputs[output] = true
			}
		}
	}
	return got
}

func within(paths []string, present map[string]bool) []string {
	var kept []string
	for _, each := range paths {
		if present[each] {
			kept = append(kept, each)
		}
	}
	return kept
}

func Migrations(files []string) []Link {
	byDir := map[string]*Link{}
	var order []string
	for _, file := range files {
		if path.Ext(file) != ".sql" {
			continue
		}
		dir := path.Dir(file)
		link, found := byDir[dir]
		if !found {
			link = &Link{Outputs: []string{path.Join(dir, "atlas.sum")}}
			byDir[dir] = link
			order = append(order, dir)
		}
		link.Sources = append(link.Sources, file)
	}
	links := make([]Link, 0, len(order))
	for _, dir := range order {
		links = append(links, *byDir[dir])
	}
	return links
}
