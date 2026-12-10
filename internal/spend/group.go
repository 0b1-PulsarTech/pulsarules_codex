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
)

const (
	noTool  = "(no tool)"
	noSkill = "(none)"
)

type Row struct {
	Key    string `json:"key"`
	Count  int    `json:"count"`
	Tokens Tokens `json:"tokens"`
	Total  int64  `json:"total"`
	Top    bool   `json:"top"`
}

type Result struct {
	By      Dimension `json:"by"`
	Unit    string    `json:"unit"`
	Rows    []Row     `json:"rows"`
	Total   Tokens    `json:"total"`
	Skipped int       `json:"skipped"`
}

func Group(turns []Turn, by Dimension, topCount int) Result {
	index := map[string]*Row{}
	var grand Tokens
	for _, turn := range turns {
		grand = grand.add(turn.Tokens)
		for _, share := range shares(turn, by) {
			row := index[share.key]
			if row == nil {
				row = &Row{Key: share.key}
				index[share.key] = row
			}
			row.Count++
			row.Tokens = row.Tokens.add(share.tokens)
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
	return Result{By: by, Unit: unit(by), Rows: rows, Total: grand}
}

type share struct {
	key    string
	tokens Tokens
}

func shares(turn Turn, by Dimension) []share {
	switch by {
	case BySession:
		return []share{{turn.Session, turn.Tokens}}
	case ByAgent:
		return []share{{turn.Agent, turn.Tokens}}
	case BySkill:
		if len(turn.Skills) == 0 {
			return []share{{noSkill, turn.Tokens}}
		}
		return split(turn.Skills, turn.Tokens)
	}
	if len(turn.Tools) == 0 {
		return []share{{noTool, turn.Tokens}}
	}
	return split(turn.Tools, turn.Tokens)
}

func split(keys []string, tokens Tokens) []share {
	count := int64(len(keys))
	out := make([]share, len(keys))
	for idx, key := range keys {
		out[idx] = share{key, Tokens{
			Input: tokens.Input / count, Output: tokens.Output / count,
			CacheRead: tokens.CacheRead / count, CacheWrite: tokens.CacheWrite / count,
		}}
	}
	out[0].tokens = out[0].tokens.add(Tokens{
		Input: tokens.Input % count, Output: tokens.Output % count,
		CacheRead: tokens.CacheRead % count, CacheWrite: tokens.CacheWrite % count,
	})
	return out
}

func unit(by Dimension) string {
	if by == BySkill || by == ByTool {
		return "uses"
	}
	return "turns"
}
