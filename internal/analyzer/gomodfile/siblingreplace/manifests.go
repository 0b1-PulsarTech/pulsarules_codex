package siblingreplace

import (
	"fmt"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

type dependency struct {
	name    string
	line    int
	isLocal bool
}

type member struct {
	file string
	name string
	deps []dependency
}

type ecosystem struct {
	manifest string
	local    string
	patterns func(src []byte) ([]string, error)
	parse    func(file string, src []byte) (member, error)
}

func ecosystems() []ecosystem {
	return []ecosystem{
		{"pubspec.yaml", "local path", dartPatterns, parseDart},
		{"package.json", "local link", nodePatterns, parseNode},
		{"pyproject.toml", "local source", pythonPatterns, parsePython},
	}
}

func (analyzer *Analyzer) manifestFindings(ctx *pass.Context, ignored []string) []finding.Finding {
	var findings []finding.Finding
	for _, eco := range ecosystems() {
		members, problems := loadMembers(ctx, analyzer.reporter, eco)
		findings = append(findings, problems...)
		findings = append(findings, analyzer.judgeMembers(members, eco, ignored)...)
	}
	return findings
}

func (analyzer *Analyzer) judgeMembers(
	members []member, eco ecosystem, ignored []string,
) []finding.Finding {
	siblings := make(map[string]bool, len(members))
	for _, mem := range members {
		siblings[mem.name] = true
	}
	var findings []finding.Finding
	for _, mem := range members {
		for _, dep := range mem.deps {
			if dep.isLocal || dep.name == mem.name || !siblings[dep.name] ||
				slices.Contains(ignored, dep.name) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				mem.file,
				dep.line,
				fmt.Sprintf("%s depends on sibling %s without a %s", mem.name, dep.name, eco.local),
				fmt.Sprintf(
					"declare %s through the workspace, a path or a link, not a registry version",
					dep.name,
				),
			))
		}
	}
	return findings
}

func loadMembers(
	ctx *pass.Context, reporter finding.Reporter, eco ecosystem,
) ([]member, []finding.Finding) {
	rootSrc, ok := ctx.Sources.Read(eco.manifest)
	if !ok {
		return nil, nil
	}
	patterns, err := eco.patterns(rootSrc)
	if err != nil {
		return nil, []finding.Finding{unparsable(reporter, eco.manifest, err)}
	}
	var members []member
	var findings []finding.Finding
	for _, file := range memberManifests(ctx, eco.manifest, patterns) {
		src, readable := ctx.Sources.Read(file)
		if !readable {
			continue
		}
		mem, parseErr := eco.parse(file, src)
		if parseErr != nil {
			findings = append(findings, unparsable(reporter, file, parseErr))
			continue
		}
		members = append(members, mem)
	}
	return members, findings
}

func memberManifests(ctx *pass.Context, manifest string, patterns []string) []string {
	var compiled []glob.Pattern
	for _, text := range patterns {
		if pattern, err := glob.Compile(text); err == nil {
			compiled = append(compiled, pattern)
		}
	}
	var files []string
	ctx.Sources.Walk(func(file, _ string) bool {
		dir := path.Dir(file)
		isMember := slices.ContainsFunc(compiled, func(pattern glob.Pattern) bool {
			return pattern.Match(dir)
		})
		if path.Base(file) == manifest && dir != "." && isMember {
			files = append(files, file)
		}
		return true
	})
	slices.Sort(files)
	return files
}
