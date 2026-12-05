package projectfile

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type sizeSettings struct {
	maxLines   int
	errorLines int
	extensions []string
}

type commentSettings struct {
	numbers []string
}

type complexitySettings struct {
	maxParams    int
	maxFuncLines int
	verbose      bool
	label        string
}

type derivedSettings struct {
	rules []any
}

func sizeSchema() pass.Schema[sizeSettings] {
	return pass.NewSchema(
		pass.Int("max_lines", "lines", 180,
			func(cfg *sizeSettings, value int) { cfg.maxLines = value }).PerPath(),
		pass.Count("error_lines", "hard cap", 0,
			func(cfg *sizeSettings, value int) { cfg.errorLines = value }).PerPath(),
		pass.Extensions([]string{".go"}, "go",
			func(cfg *sizeSettings, value []string) { cfg.extensions = value }),
	).Across(func(cfg sizeSettings) string {
		if cfg.errorLines > 0 && cfg.errorLines <= cfg.maxLines {
			return "error_lines: must be above max_lines"
		}
		return ""
	})
}

func commentSchema() pass.Schema[commentSettings] {
	return pass.NewSchema(
		pass.Strings("allowed_numbers", "numbers", []string{"0"},
			func(cfg *commentSettings, value []string) { cfg.numbers = value }),
	)
}

func complexitySchema() pass.Schema[complexitySettings] {
	return pass.NewSchema(
		pass.Int("max_params", "params", 5,
			func(cfg *complexitySettings, value int) { cfg.maxParams = value }).PerPath(),
		pass.Int("max_func_lines", "lines", 50,
			func(cfg *complexitySettings, value int) { cfg.maxFuncLines = value }),
		pass.Bool("verbose", "chatty", false,
			func(cfg *complexitySettings, value bool) { cfg.verbose = value }),
		pass.Text("label", "tag", "",
			func(cfg *complexitySettings, value string) { cfg.label = value }),
	)
}

func derivedSchema() pass.Schema[derivedSettings] {
	return pass.NewSchema(
		pass.Opaque("derived", "rules", "none",
			func(raw any) ([]any, string) {
				items, isList := raw.([]any)
				if !isList {
					return nil, "want a list"
				}
				return items, ""
			},
			func(cfg *derivedSettings, value []any) { cfg.rules = value }),
	)
}

func testSchemas() map[string]pass.ParamSchema {
	return map[string]pass.ParamSchema{
		"commit-size": derivedSchema(),
		"file-size":   sizeSchema(),
		"big-comment": commentSchema(),
		"complexity":  complexitySchema(),
	}
}
