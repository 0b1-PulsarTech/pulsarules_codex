package spend

import (
	"fmt"
	"io"
	"slices"
)

type CacheRow struct {
	Session string
	Calls   int
	Losses  int
	Fresh   int64
	Read    int64
}

func CacheRows(turns []Turn) []CacheRow {
	rows := map[string]*CacheRow{}
	// The prompt of each thread's last call, which the next call should find in the cache.
	prompts := map[string]int64{}
	var order []string
	for _, turn := range turns {
		// A host writes lines of its own with no usage; none of them called the model.
		if turn.Tokens.Input+turn.Tokens.CacheRead+turn.Tokens.CacheWrite == 0 {
			continue
		}
		row, seen := rows[turn.Session]
		if !seen {
			row = &CacheRow{Session: turn.Session}
			rows[turn.Session] = row
			order = append(order, turn.Session)
		}
		fresh := turn.Tokens.Input + turn.Tokens.CacheWrite
		row.Calls++
		row.Fresh += fresh
		row.Read += turn.Tokens.CacheRead
		if turn.Tokens.CacheRead < prompts[turn.Thread]/2 {
			row.Losses++
		}
		prompts[turn.Thread] = fresh + turn.Tokens.CacheRead
	}
	result := make([]CacheRow, 0, len(order))
	for _, session := range order {
		result = append(result, *rows[session])
	}
	slices.SortStableFunc(
		result,
		func(left, right CacheRow) int { return right.Losses - left.Losses },
	)
	return result
}

func WriteCache(out io.Writer, rows []CacheRow) error {
	if len(rows) == 0 {
		if _, err := fmt.Fprintln(out, "no model call matched this project"); err != nil {
			return fmt.Errorf("write cache report: %w", err)
		}
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(
			out, "%s calls=%d losses=%d fresh/call=%d read/call=%d\n", row.Session, row.Calls,
			row.Losses, row.Fresh/int64(row.Calls), row.Read/int64(row.Calls),
		); err != nil {
			return fmt.Errorf("write cache report: %w", err)
		}
	}
	return nil
}
