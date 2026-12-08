package examplecompile

import (
	"fmt"
	"os/exec"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type Options struct {
	Scratch string
	Look    func(name string) (string, error)
	Run     func(cmd process.Command) (process.Result, error)
	NotRun  func(line string)
}

func (opts Options) withDefaults() Options {
	if opts.Look == nil {
		opts.Look = exec.LookPath
	}
	if opts.Run == nil {
		opts.Run = command.Execute
	}
	if opts.NotRun == nil {
		opts.NotRun = func(string) {}
	}
	return opts
}

func Run(opts Options, examples []Example) []string {
	opts = opts.withDefaults()
	var problems []string
	for _, tool := range specs() {
		mine := slices.DeleteFunc(slices.Clone(examples), func(example Example) bool {
			return example.Lang != tool.lang
		})
		if len(mine) == 0 {
			continue
		}
		if _, err := opts.Look(tool.tool); err != nil {
			opts.NotRun(fmt.Sprintf(
				"not run: %s not found; %d %s examples left uncompiled",
				tool.tool,
				len(mine),
				tool.lang,
			))
			continue
		}
		problems = append(problems, opts.compile(tool, mine)...)
	}
	return problems
}

func (opts Options) compile(tool spec, examples []Example) []string {
	plain := shape{dir: string(tool.lang), suffix: tool.suffix}
	hits, problem := opts.pass(tool, plain, examples)
	if problem != "" {
		return []string{problem}
	}
	if tool.bodyPrefix != "" {
		hits = opts.retryAsBody(tool, examples, hits)
	}
	problems := make([]string, 0, len(hits))
	for _, found := range hits {
		where := found.item.File
		if found.index >= 0 {
			where = examples[found.index].Locate(found.item.Line)
		}
		problems = append(problems, fmt.Sprintf(
			"%s: %s example: %s %s", where, tool.lang, found.item.Code, found.item.Message,
		))
	}
	return problems
}

func (opts Options) retryAsBody(tool spec, examples []Example, hits []hit) []hit {
	var failing []int
	for _, found := range hits {
		if found.index >= 0 && !slices.Contains(failing, found.index) {
			failing = append(failing, found.index)
		}
	}
	if len(failing) == 0 {
		return hits
	}
	again := make([]Example, 0, len(failing))
	for _, index := range failing {
		again = append(again, examples[index])
	}
	body := shape{
		dir:    string(tool.lang) + "-body",
		prefix: tool.bodyPrefix,
		suffix: tool.bodySuffix,
	}
	second, problem := opts.pass(tool, body, again)
	if problem != "" {
		return hits
	}
	return slices.DeleteFunc(hits, func(found hit) bool {
		at := slices.Index(failing, found.index)
		return at >= 0 &&
			!slices.ContainsFunc(second, func(other hit) bool { return other.index == at })
	})
}
