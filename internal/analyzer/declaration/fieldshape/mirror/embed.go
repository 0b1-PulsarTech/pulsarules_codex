package mirror

import "path"

func sameDir(left, right Side) bool { return path.Dir(left.Path) == path.Dir(right.Path) }

func Subset(small, big Side) bool {
	if !sameDir(small, big) {
		return false
	}
	for name, ident := range small.Items {
		if big.Items[name] != ident {
			return false
		}
	}
	return true
}

func StrictSubset(small, big Side) bool {
	return Subset(small, big) && len(small.Items) < len(big.Items)
}

func EmbedTarget(sides []Side) (small int, others []string, ok bool) {
	for at := range sides {
		others = others[:0]
		for other := range sides {
			if other != at && StrictSubset(sides[at], sides[other]) {
				others = append(others, sides[other].Name)
			}
		}
		if len(others) == len(sides)-1 {
			return at, others, true
		}
	}
	return 0, nil, false
}
