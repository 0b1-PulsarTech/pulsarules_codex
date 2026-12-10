package historyleak

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "history-leak",
		Summary:  "a private or tool term in a commit message, identity or committed file",
		Severity: "error",
		Schema:   schema(),
	}
}

type settings struct {
	privateTerms   []string
	detect         []string
	detectExempt   pass.Globs
	isScanRequired bool
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			ParamPrivateTerms, "terms no commit message, identity or blob may name", nil,
			func(cfg *settings, value []string) { cfg.privateTerms = value },
		),
		pass.Strings(
			ParamDetect, "built-in detectors to run: home-path, ipv4", nil,
			func(cfg *settings, value []string) { cfg.detect = value },
		),
		pass.GlobList(
			ParamDetectExempt, "globs of fixture files the built-in detectors skip",
			[]string{"**/testdata/**"},
			func(cfg *settings, value pass.Globs) { cfg.detectExempt = value },
		),
		pass.Bool(
			ParamRequireScanned, "report an error when a non-empty range scans zero lines", false,
			func(cfg *settings, value bool) { cfg.isScanRequired = value },
		),
	)
}
