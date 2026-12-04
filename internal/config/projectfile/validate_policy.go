package projectfile

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func clip(value string) string {
	return strictyaml.ClipValue(value)
}

func (val *validator) checkPolicy(policy PolicyEntry) {
	chosen := []struct{ key, value string }{
		{config.PolicyCommitGate, policy.CommitGate},
		{config.PolicyGeneratedCode, policy.GeneratedCode},
		{config.PolicyTagMove, policy.TagMove},
	}
	for _, entry := range chosen {
		if entry.value == "" || slices.Contains(config.PolicyValues(entry.key), entry.value) {
			continue
		}
		val.fail(val.root.Key("policy").Key(entry.key), "%s",
			config.UnknownPolicy(entry.key, clip(entry.value)))
	}
}

func (val *validator) checkLayoutPolicy(file *File) {
	if file.Layout != "" && !config.ValidLayout(file.Layout) {
		val.fail(val.root.Key("layout"), "%s",
			config.UnknownLayout("unknown layout", clip(file.Layout)))
	}
	val.checkPolicy(file.Policy)
	val.checkErrors(file.Errors)
}

func (val *validator) checkErrors(errs ErrorsEntry) {
	if errs.ResultForm == "" || slices.Contains(config.ResultForms(), errs.ResultForm) {
		return
	}
	val.fail(val.root.Key("errors").Key(config.ErrorsResultForm), "%s",
		config.UnknownResultForm(clip(errs.ResultForm)))
}
