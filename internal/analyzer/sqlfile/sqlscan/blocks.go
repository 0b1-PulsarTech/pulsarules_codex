package sqlscan

import "strings"

type Query struct {
	Name    string
	Command string
	Line    int
	Body    string
}

func SplitQueries(src string) []Query {
	var queries []Query
	for idx, text := range strings.Split(src, "\n") {
		name, command, ok := parseHeader(text)
		if ok {
			queries = append(queries, Query{Name: name, Command: command, Line: idx + 1})
			continue
		}
		if len(queries) == 0 {
			continue
		}
		last := &queries[len(queries)-1]
		last.Body += text + "\n"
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
