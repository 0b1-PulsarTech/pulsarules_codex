package gotestjson

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

type Outcome struct {
	Failed []string
	Passed int
}

type event struct {
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
}

func Decode(input io.Reader) (Outcome, error) {
	reader := bufio.NewReader(input)
	failed := map[string]bool{}
	var outcome Outcome
	for {
		line, err := reader.ReadBytes('\n')
		var ev event
		if json.Unmarshal(line, &ev) == nil && ev.Package != "" && ev.Test == "" {
			switch ev.Action {
			case "fail":
				failed[ev.Package] = true
			case "pass":
				outcome.Passed++
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Outcome{}, fmt.Errorf("read go test json: %w", err)
		}
	}
	for pkg := range failed {
		outcome.Failed = append(outcome.Failed, pkg)
	}
	slices.Sort(outcome.Failed)
	return outcome, nil
}

func RerunArgs(run, failed []string) []string {
	const subcommandEnd = 2
	if len(failed) == 0 || len(run) < subcommandEnd {
		return slices.Clone(run)
	}
	args := slices.Clone(run[:subcommandEnd])
	rest := run[subcommandEnd:]
	for idx := 0; idx < len(rest); idx++ {
		switch {
		case rest[idx] == "-p":
			idx++
		case isPattern(rest[idx]):
		default:
			args = append(args, rest[idx])
		}
	}
	args = append(args, "-p", "1")
	return append(args, failed...)
}

func isPattern(arg string) bool {
	return arg == "." || arg == "./..." || strings.HasPrefix(arg, "./")
}
