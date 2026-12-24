package finding

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

type Unavailable struct {
	Analyzer string `json:"analyzer"`
	Reason   string `json:"reason"`
}

type NotRun struct {
	mu    sync.Mutex
	items []Unavailable
}

func (notRun *NotRun) Report(analyzer, reason string) {
	notRun.mu.Lock()
	defer notRun.mu.Unlock()
	item := Unavailable{Analyzer: analyzer, Reason: reason}
	if !slices.Contains(notRun.items, item) {
		notRun.items = append(notRun.items, item)
	}
}

func (notRun *NotRun) Items() []Unavailable {
	notRun.mu.Lock()
	defer notRun.mu.Unlock()
	return slices.Clone(notRun.items)
}

type Gaps struct {
	mu    sync.Mutex
	items []string
}

func (gaps *Gaps) Report(reason string) {
	gaps.mu.Lock()
	defer gaps.mu.Unlock()
	if !slices.Contains(gaps.items, reason) {
		gaps.items = append(gaps.items, reason)
	}
}

func (gaps *Gaps) Items() []string {
	gaps.mu.Lock()
	defer gaps.mu.Unlock()
	return slices.Clone(gaps.items)
}

func NotRunLine(missing []Unavailable) string {
	if len(missing) == 0 {
		return ""
	}
	parts := make([]string, 0, len(missing))
	for _, item := range missing {
		parts = append(parts, item.Analyzer+" ("+item.Reason+")")
	}
	noun := "analyzers"
	if len(missing) == 1 {
		noun = "analyzer"
	}
	return fmt.Sprintf("%d %s did not run: %s", len(missing), noun, strings.Join(parts, ", "))
}
