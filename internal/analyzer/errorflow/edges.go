package errorflow

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

func parseEdges(entries []string) (edges map[string]bool, problems []string) {
	edgeLine := regexp.MustCompile(`^(?P<path>\S+)\s+# edge: \S`)
	edges = make(map[string]bool, len(entries))
	for _, entry := range entries {
		match := edgeLine.FindStringSubmatch(entry)
		if match == nil {
			problems = append(
				problems,
				fmt.Sprintf("edge entry %q has no \"# edge: <why>\" reason", entry),
			)
			continue
		}
		edges[strings.TrimSpace(match[edgeLine.SubexpIndex("path")])] = true
	}
	return edges, problems
}

func sortedKeys(values map[string]bool) []string {
	return slices.Sorted(maps.Keys(values))
}
