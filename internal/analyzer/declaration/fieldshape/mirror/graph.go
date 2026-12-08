package mirror

func find(parents map[int]int, item int) int {
	for parents[item] != item {
		parents[item] = parents[parents[item]]
		item = parents[item]
	}
	return item
}

func Components[Key comparable](edges [][2]Key, merge bool) [][]int {
	index := map[Key]int{}
	slot := func(item Key) int {
		if at, seen := index[item]; seen {
			return at
		}
		index[item] = len(index)
		return index[item]
	}
	parents := map[int]int{}
	ends := make([][2]int, len(edges))
	for edge, pair := range edges {
		ends[edge] = [2]int{slot(pair[0]), slot(pair[1])}
		parents[ends[edge][0]], parents[ends[edge][1]] = ends[edge][0], ends[edge][1]
	}
	if merge {
		for _, pair := range ends {
			parents[find(parents, pair[0])] = find(parents, pair[1])
		}
	}
	var groups [][]int
	at := map[int]int{}
	for edge, pair := range ends {
		key := edge
		if merge {
			key = find(parents, pair[0])
		}
		group, seen := at[key]
		if !seen {
			group = len(groups)
			at[key] = group
			groups = append(groups, nil)
		}
		groups[group] = append(groups[group], edge)
	}
	return groups
}
