package ordertiebreak

import "strings"

type query struct {
	name    string
	command string
	line    int
	body    string
}

func splitQueries(src string) []query {
	var queries []query
	for idx, text := range strings.Split(src, "\n") {
		name, command, ok := parseHeader(text)
		if ok {
			queries = append(queries, query{name: name, command: command, line: idx + 1})
			continue
		}
		if len(queries) == 0 {
			continue
		}
		last := &queries[len(queries)-1]
		last.body += text + "\n"
	}
	return queries
}

func parseHeader(text string) (name, command string, ok bool) {
	rest, found := strings.CutPrefix(strings.TrimSpace(text), "--")
	if !found {
		return "", "", false
	}
	rest, found = strings.CutPrefix(strings.TrimSpace(rest), "name:")
	if !found {
		return "", "", false
	}
	fields := strings.Fields(rest)
	if len(fields) < 2 {
		return "", "", false
	}
	return fields[0], fields[1], true
}
