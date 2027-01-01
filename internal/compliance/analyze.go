package compliance

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

type Row struct {
	Project    string
	Agent      string
	IsGuide    bool
	Events     int
	Complied   int
	Ignored    int
	Other      int
	Unresolved int
}

type Report struct {
	Rows      []Row
	Unmatched int
}

type rowKey struct {
	project, agent string
	isGuide        bool
}

func Analyze(dir, project string, log eventlog.Log, since time.Time) (report Report, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(dir); err != nil {
		return Report{}, fmt.Errorf("open transcripts: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	var runs []run
	if runs, err = listRuns(root, since); err != nil {
		return Report{}, err
	}
	index := map[rowKey]*Row{}
	for _, one := range runs {
		keys, unmatched := one.events(log)
		report.Unmatched += unmatched
		for _, event := range keys {
			key := rowKey{project, one.agent, event.isGuide}
			row := index[key]
			if row == nil {
				row = &Row{Project: project, Agent: one.agent, IsGuide: event.isGuide}
				index[key] = row
			}
			row.add(judge(one.calls, event.at, event.key))
		}
	}
	for _, row := range index {
		report.Rows = append(report.Rows, *row)
	}
	slices.SortFunc(report.Rows, func(left, right Row) int {
		return cmp.Or(
			compareGuide(left.IsGuide, right.IsGuide),
			strings.Compare(left.Project, right.Project),
			strings.Compare(left.Agent, right.Agent),
		)
	})
	return report, nil
}

func (row *Row) add(got Verdict) {
	row.Events++
	switch got {
	case Complied:
		row.Complied++
	case Ignored:
		row.Ignored++
	case Unresolved:
		row.Unresolved++
	case Other:
		row.Other++
	}
}

func compareGuide(left, right bool) int {
	switch {
	case left == right:
		return 0
	case right:
		return -1
	}
	return 1
}

type located struct {
	at      int
	key     string
	isGuide bool
}

func (one *run) events(log eventlog.Log) (found []located, unmatched int) {
	for _, before := range one.guides {
		found = append(found, located{at: before - 1, isGuide: true})
	}
	for _, id := range one.steerIDs {
		if at := slices.IndexFunc(
			one.calls,
			func(call Call) bool { return call.ID == id },
		); at >= 0 {
			found = append(found, located{at: at})
		}
	}
	return one.wholeReads(log, found)
}

func (one *run) wholeReads(log eventlog.Log, found []located) (all []located, unmatched int) {
	from := 0
	for _, event := range log.Read(one.session, one.agentID) {
		if event.Kind != "whole-read" {
			continue
		}
		at := one.firstRead(event.Key, from)
		if at < 0 {
			unmatched++
			continue
		}
		from = at + 1
		found = append(found, located{at: at, key: event.Key})
	}
	return found, unmatched
}

func (one *run) firstRead(key string, from int) int {
	for at := from; at < len(one.calls); at++ {
		if one.calls[at].reads(key) {
			return at
		}
	}
	return -1
}
