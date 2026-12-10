package spend

import (
	"cmp"
	"slices"
	"strings"
)

type Dimension string

const (
	BySession Dimension = "session"
	ByAgent   Dimension = "agent"
	BySkill   Dimension = "skill"
	ByTool    Dimension = "tool"
	ByCommand Dimension = "command"
)

const (
	noTool    = "(no tool)"
	noSkill   = "(none)"
	noCommand = "(no shell)"
)

type Row struct {
	Key    string `json:"key"`
	Count  int    `json:"count"`
	Tokens Tokens `json:"tokens"`
	Total  int64  `json:"total"`
	Top    bool   `json:"top"`
	// ResultBytes is the size of the tool results the rows' calls returned.
	ResultBytes int64   `json:"result_bytes"`
	Cost        float64 `json:"cost,omitempty"`
}

type Result struct {
	By       Dimension `json:"by"`
	Unit     string    `json:"unit"`
	Rows     []Row     `json:"rows"`
	Total    Tokens    `json:"total"`
	Skipped  int       `json:"skipped"`
	Cost     float64   `json:"cost,omitempty"`
	Priced   bool      `json:"priced,omitempty"`
	Unpriced int       `json:"unpriced,omitempty"`
}

func Group(turns []Turn, by Dimension, topCount int) Result {
	index := map[string]*Row{}
	var grand Tokens
	var cost float64
	for _, turn := range turns {
		grand = grand.add(turn.Tokens)
		cost += turn.Cost
		for _, share := range shares(turn, by) {
			row := rowFor(index, share.key)
			row.Count++
			row.Tokens = row.Tokens.add(share.tokens)
			row.Cost += share.cost
		}
		for _, held := range byteShares(turn, by) {
			rowFor(index, held.key).ResultBytes += held.bytes
		}
	}
	rows := make([]Row, 0, len(index))
	for _, row := range index {
		row.Total = row.Tokens.Total()
		rows = append(rows, *row)
	}
	slices.SortFunc(rows, func(left, right Row) int {
		return cmp.Or(cmp.Compare(right.Total, left.Total), strings.Compare(left.Key, right.Key))
	})
	for idx := range min(topCount, len(rows)) {
		rows[idx].Top = true
	}
	return Result{By: by, Unit: unit(by), Rows: rows, Total: grand, Cost: cost}
}

func rowFor(index map[string]*Row, key string) *Row {
	row := index[key]
	if row == nil {
		row = &Row{Key: key}
		index[key] = row
	}
	return row
}

type share struct {
	key    string
	tokens Tokens
	cost   float64
}

func shares(turn Turn, by Dimension) []share {
	switch by {
	case BySession:
		return split([]string{turn.Session}, turn)
	case ByAgent:
		return split([]string{turn.Agent}, turn)
	case BySkill:
		return split(orDefault(turn.Skills, noSkill), turn)
	case ByCommand:
		return split(orDefault(turn.Commands, noCommand), turn)
	}
	return split(orDefault(turn.Tools, noTool), turn)
}

func orDefault(keys []string, fallback string) []string {
	if len(keys) == 0 {
		return []string{fallback}
	}
	return keys
}

func split(keys []string, turn Turn) []share {
	tokens := turn.Tokens
	count := int64(len(keys))
	out := make([]share, len(keys))
	for idx, key := range keys {
		out[idx] = share{key, Tokens{
			Input: tokens.Input / count, Output: tokens.Output / count,
			CacheRead: tokens.CacheRead / count, CacheWrite: tokens.CacheWrite / count,
		}, turn.Cost / float64(count)}
	}
	out[0].tokens = out[0].tokens.add(Tokens{
		Input: tokens.Input % count, Output: tokens.Output % count,
		CacheRead: tokens.CacheRead % count, CacheWrite: tokens.CacheWrite % count,
	})
	return out
}

func unit(by Dimension) string {
	if by == BySkill || by == ByTool || by == ByCommand {
		return "uses"
	}
	return "turns"
}
