package spend

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

func WriteJSON(out io.Writer, result Result) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("encode spend: %w", err)
	}
	return nil
}

func WriteText(out io.Writer, result Result) error {
	if _, err := fmt.Fprintf(out, "spend by %s (tokens: input, output, cache read, cache write)\n",
		result.By); err != nil {
		return fmt.Errorf("write spend: %w", err)
	}
	for _, row := range result.Rows {
		mark := " "
		if row.Top {
			mark = "*"
		}
		if _, err := fmt.Fprintf(
			out,
			"%s %-40s %s=%-5d in=%d out=%d cr=%d cw=%d total=%d (%s)\n",
			mark,
			clean(row.Key),
			result.Unit,
			row.Count,
			row.Tokens.Input,
			row.Tokens.Output,
			row.Tokens.CacheRead,
			row.Tokens.CacheWrite,
			row.Total,
			percent(row.Total, result),
		); err != nil {
			return fmt.Errorf("write spend: %w", err)
		}
	}
	total := result.Total
	if _, err := fmt.Fprintf(out, "total in=%d out=%d cr=%d cw=%d total=%d  (* = top spender)\n",
		total.Input, total.Output, total.CacheRead, total.CacheWrite, total.Total()); err != nil {
		return fmt.Errorf("write spend: %w", err)
	}
	return nil
}

func percent(value int64, result Result) string {
	grand := result.Total.Total()
	if grand == 0 {
		return "0%"
	}
	return fmt.Sprintf("%.1f%%", float64(value)*100/float64(grand))
}

func clean(key string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsControl(char) {
			return -1
		}
		return char
	}, key)
}
