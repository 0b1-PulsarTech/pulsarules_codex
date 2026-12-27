package filesize

import (
	"bytes"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "file-size"

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
	hardCap  finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatProject),
		// A severity override on file-size downgrades the cap too, since both share one ID.
		hardCap: finding.NewReporter(ID, finding.SeverityError, finding.CatProject),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	base, _ := analyzer.schema.Decode(ctx.Params(ID))
	eligible := pass.ExtensionFilter(ctx, ID, base.extensions)
	return ctx.EachSource(
		eligible,
		func(fc pass.FileChange, src []byte) []finding.Finding {
			cfg, _ := analyzer.schema.Decode(ctx.ParamsAt(ID, fc.Path))
			limits := newLineLimits(cfg.maxLines, cfg.errorLines)
			lines := countLines(src)
			limit, hardLimit := limits.forFile(fc), limits.hardFor(fc)
			switch {
			case hardLimit > 0 && lines > hardLimit:
				return []finding.Finding{
					analyzer.hardCap.At(
						fc.Path,
						0,
						fmt.Sprintf("file is %d lines, hard cap %d", lines, hardLimit),
						fmt.Sprintf(
							"split into smaller files (hard cap %d lines per file)", hardLimit,
						),
					).Sized(finding.Size{Of: "lines", Value: lines}),
				}
			case lines <= limit:
				return nil
			}
			return []finding.Finding{analyzer.reporter.At(
				fc.Path,
				0,
				fmt.Sprintf("file is %d lines, max %d", lines, limit),
				fmt.Sprintf("split into smaller files (max %d lines per file)", limit),
			).Sized(finding.Size{Of: "lines", Value: lines})}
		},
	)
}

func countLines(src []byte) int {
	return bytes.Count(src, []byte{'\n'})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "source-files",
		Summary:  "a source file longer than max_lines",
		Severity: "warning, error past the hard cap",
		Schema:   schema(),
	}
}
