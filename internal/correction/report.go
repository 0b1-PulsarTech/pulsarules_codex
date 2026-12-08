package correction

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type clusterJSON struct {
	Count      int        `json:"count"`
	Sessions   []string   `json:"sessions"`
	Dates      []string   `json:"dates"`
	Excerpts   []string   `json:"excerpts,omitempty"`
	Suggestion Suggestion `json:"suggestion"`
}

type resultJSON struct {
	Scanned  int           `json:"scanned"`
	Found    int           `json:"found"`
	Clusters []clusterJSON `json:"clusters"`
}

func WriteText(out io.Writer, result Result, noExcerpts bool) error {
	var text strings.Builder
	if !noExcerpts {
		text.WriteString("# this output contains user text; pass --no-excerpts to omit it\n")
	}
	fmt.Fprintf(&text, "scanned=%d found=%d clusters=%d\n",
		result.Scanned, result.Found, len(result.Clusters))
	for index, cluster := range result.Clusters {
		fmt.Fprintf(&text, "cluster %d count=%d suggestion=%q\n",
			index+1, cluster.Count, cluster.Suggestion.String())
		fmt.Fprintf(&text, "  sessions=%s\n", capped(shortIDs(cluster.Sessions)))
		fmt.Fprintf(&text, "  dates=%s\n", capped(cluster.Dates))
		if noExcerpts {
			continue
		}
		for _, excerpt := range cluster.Excerpts {
			fmt.Fprintf(&text, "  excerpt: %s\n", excerpt)
		}
	}
	if _, err := io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write corrections: %w", err)
	}
	return nil
}

func WriteJSON(out io.Writer, result Result, noExcerpts bool) error {
	view := resultJSON{
		Scanned: result.Scanned, Found: result.Found, Clusters: []clusterJSON{},
	}
	for _, cluster := range result.Clusters {
		item := clusterJSON{
			Count:      cluster.Count,
			Sessions:   shortIDs(cluster.Sessions),
			Dates:      cluster.Dates,
			Suggestion: cluster.Suggestion,
		}
		if !noExcerpts {
			item.Excerpts = cluster.Excerpts
		}
		view.Clusters = append(view.Clusters, item)
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(view); err != nil {
		return fmt.Errorf("write corrections: %w", err)
	}
	return nil
}

func shortIDs(ids []string) []string {
	const shortSession = 8
	short := make([]string, len(ids))
	for index, id := range ids {
		short[index] = id[:min(len(id), shortSession)]
	}
	return short
}

func capped(items []string) string {
	const listLimit = 5
	if len(items) <= listLimit {
		return strings.Join(items, ",")
	}
	return fmt.Sprintf("%s,+%d", strings.Join(items[:listLimit], ","), len(items)-listLimit)
}
