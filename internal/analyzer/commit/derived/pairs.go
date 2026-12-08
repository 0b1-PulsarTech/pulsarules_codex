package derived

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const Key = "derived"

type Pair struct {
	Source    pass.Globs
	Generated pass.Globs
}

func (pair Pair) Link(files []string) Link {
	var link Link
	for _, file := range files {
		if pair.Source.Match(file) {
			link.Sources = append(link.Sources, file)
		}
		if pair.Generated.Match(file) {
			link.Outputs = append(link.Outputs, file)
		}
	}
	return link
}

func Links(pairs []Pair, files []string) []Link {
	links := make([]Link, 0, len(pairs))
	for _, pair := range pairs {
		links = append(links, pair.Link(files))
	}
	return links
}

func Decode(raw any) ([]Pair, string) {
	pairs, problems := ReadPairs(pass.ParamSet{Key: raw}, Key)
	return pairs, strings.Join(problems, "; ")
}

func ReadPairs(params pass.ParamSet, key string) (pairs []Pair, problems []string) {
	for idx, entry := range entries(params[key]) {
		pair, found := readPair(entry)
		problems = append(problems, prefixed(key, idx, found)...)
		if len(found) == 0 {
			pairs = append(pairs, pair)
		}
	}
	if raw, isSet := params[key]; isSet && entries(raw) == nil {
		problems = append(
			problems,
			fmt.Sprintf("%s must be a list of {source, generated} maps", key),
		)
	}
	return pairs, problems
}

func entries(raw any) []map[string]any {
	switch val := raw.(type) {
	case []map[string]any:
		return val
	case []any:
		maps := make([]map[string]any, 0, len(val))
		for _, item := range val {
			entry, _ := item.(map[string]any)
			maps = append(maps, entry)
		}
		return maps
	}
	return nil
}

func readPair(entry map[string]any) (Pair, []string) {
	const (
		keySource    = "source"
		keyGenerated = "generated"
	)
	source, srcProblems := pass.ParamSet{keySource: entry[keySource]}.Globs(keySource)
	generated, genProblems := pass.ParamSet{keyGenerated: entry[keyGenerated]}.Globs(keyGenerated)
	problems := append(srcProblems, genProblems...)
	if len(source) != 1 {
		problems = append(problems, "source must be one glob string")
	}
	if len(generated) == 0 {
		problems = append(problems, "generated must list at least one glob")
	}
	var unknown []string
	for key := range entry {
		if key != keySource && key != keyGenerated {
			unknown = append(unknown, fmt.Sprintf("unknown key %q", key))
		}
	}
	slices.Sort(unknown)
	problems = append(problems, unknown...)
	problems = append(problems, tooBroad(keySource, entry[keySource])...)
	problems = append(problems, tooBroad(keyGenerated, entry[keyGenerated])...)
	return Pair{Source: source, Generated: generated}, problems
}

func tooBroad(key string, raw any) []string {
	// An extensionless name at the root is matched only by a glob that takes every path.
	const probe = "probe-name"
	var problems []string
	for _, each := range (pass.ParamSet{key: raw}).Strings(key, nil) {
		globs, _ := pass.ParamSet{key: each}.Globs(key)
		if globs.Match(probe) {
			problems = append(problems, fmt.Sprintf("%s %q matches every path", key, each))
		}
	}
	return problems
}

func prefixed(key string, idx int, problems []string) []string {
	out := make([]string, 0, len(problems))
	for _, problem := range problems {
		out = append(out, fmt.Sprintf("invalid %s entry %d: %s", key, idx, problem))
	}
	return out
}
