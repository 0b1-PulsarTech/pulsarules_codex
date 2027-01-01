package finding

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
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

const UnreadMark = "files could not be read:"

type Unread struct {
	mu      sync.Mutex
	reasons map[string]string
}

func (unread *Unread) Note(path, reason string) {
	unread.mu.Lock()
	defer unread.mu.Unlock()
	if unread.reasons == nil {
		unread.reasons = map[string]string{}
	}
	unread.reasons[path] = reason
}

func (unread *Unread) Items() []string {
	const shown = 3
	unread.mu.Lock()
	defer unread.mu.Unlock()
	byReason := map[string][]string{}
	for _, path := range slices.Sorted(maps.Keys(unread.reasons)) {
		byReason[unread.reasons[path]] = append(
			byReason[unread.reasons[path]],
			printable.Path(path),
		)
	}
	lines := make([]string, 0, len(byReason))
	for _, reason := range slices.Sorted(maps.Keys(byReason)) {
		paths := byReason[reason]
		named := strings.Join(paths[:min(shown, len(paths))], ", ")
		if rest := len(paths) - shown; rest > 0 {
			named += fmt.Sprintf(" and %d more", rest)
		}
		lines = append(lines, fmt.Sprintf("%d %s %s: %s", len(paths), UnreadMark, named, reason))
	}
	return lines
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
