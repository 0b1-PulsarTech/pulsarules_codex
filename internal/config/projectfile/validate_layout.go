package projectfile

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/config"

func (val *validator) checkLayoutPolicy(file *File) {
	if file.Layout != "" && !config.ValidLayout(file.Layout) {
		val.fail(val.root.Key("layout"), "%s",
			config.UnknownLayout("unknown layout", clip(file.Layout)))
	}
	val.checkPolicy(file.Policy)
}
