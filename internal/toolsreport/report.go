package toolsreport

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Call struct {
	Name  string
	Count int
}

type Row struct {
	Agent      string
	Turns      int
	IsDeclared bool
	Declared   []string
	Servers    []Call
	Native     []Call
	Undeclared []string
	Idle       []string
}

func Build(turns []spend.Turn, declared map[string]knowledge.Subagent, tracker string) []Row {
	type tally struct {
		turns   int
		servers map[string]int
		native  map[string]int
	}
	byAgent := map[string]*tally{}
	for _, turn := range turns {
		entry := byAgent[turn.Agent]
		if entry == nil {
			entry = &tally{servers: map[string]int{}, native: map[string]int{}}
			byAgent[turn.Agent] = entry
		}
		entry.turns++
		for _, tool := range turn.Tools {
			if server, ok := serverOf(tool); ok {
				entry.servers[server]++
				continue
			}
			entry.native[tool]++
		}
	}
	rows := make([]Row, 0, len(byAgent))
	for _, agent := range slices.Sorted(maps.Keys(byAgent)) {
		entry := byAgent[agent]
		subagent, isDeclared := declared[agent]
		row := Row{
			Agent: agent, Turns: entry.turns, IsDeclared: isDeclared, Declared: subagent.MCP,
			Servers: calls(entry.servers), Native: calls(entry.native),
		}
		if isDeclared {
			// Every subagent keeps the tracker server, declared or not.
			row.Undeclared = slices.DeleteFunc(slices.Sorted(maps.Keys(entry.servers)),
				func(server string) bool { return server == tracker || subagent.AllowsMCP(server) })
			if !slices.Contains(subagent.MCP, knowledge.MCPAll) {
				row.Idle = slices.DeleteFunc(slices.Clone(subagent.MCP),
					func(server string) bool { return entry.servers[server] > 0 })
			}
		}
		rows = append(rows, row)
	}
	slices.SortStableFunc(
		rows,
		func(left, right Row) int { return cmp.Compare(right.Turns, left.Turns) },
	)
	return rows
}

func serverOf(tool string) (string, bool) {
	const mcpPrefix = "mcp__"

	rest, ok := strings.CutPrefix(tool, mcpPrefix)
	if !ok {
		return "", false
	}
	server, _, _ := strings.Cut(rest, "__")
	return server, true
}

func calls(counts map[string]int) []Call {
	list := make([]Call, 0, len(counts))
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		list = append(list, Call{Name: name, Count: counts[name]})
	}
	slices.SortStableFunc(
		list,
		func(left, right Call) int { return cmp.Compare(right.Count, left.Count) },
	)
	return list
}

func WriteText(out io.Writer, rows []Row) error {
	for _, row := range rows {
		declared := "n/a (not a declared subagent)"
		if row.IsDeclared {
			declared = listOr(row.Declared, "none")
		}
		_, err := fmt.Fprintf(out,
			"%s (%d turns)\n  declared mcp:   %s\n  called mcp:     %s\n  called native:  %s\n",
			row.Agent, row.Turns, declared, joinCalls(row.Servers), joinCalls(row.Native),
		)
		if err != nil {
			return fmt.Errorf("write tools report: %w", err)
		}
		if _, err = fmt.Fprintf(out, "  declared, never called: %s\n  called, not declared:   %s\n",
			listOr(row.Idle, "-"), listOr(row.Undeclared, "-")); err != nil {
			return fmt.Errorf("write tools report: %w", err)
		}
	}
	return nil
}

func listOr(items []string, empty string) string {
	if len(items) == 0 {
		return empty
	}
	return strings.Join(items, ", ")
}

func joinCalls(list []Call) string {
	const shown = 8
	if len(list) == 0 {
		return "none"
	}
	parts := make([]string, 0, shown+1)
	for pos, call := range list {
		if pos == shown {
			parts = append(parts, fmt.Sprintf("+%d more", len(list)-shown))
			break
		}
		parts = append(parts, fmt.Sprintf("%s x%d", call.Name, call.Count))
	}
	return strings.Join(parts, ", ")
}
