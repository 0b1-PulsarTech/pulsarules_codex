package hookcfg

import "cmp"

const ModeReport Mode = "report"

type SubagentStop struct {
	Mode Mode `yaml:"mode"`
}

type PostEdit struct {
	Mode Mode `yaml:"mode"`
}

func SubagentStopModes() []Mode {
	return []Mode{ModeDeny, ModeReport, ModeOff}
}

func (stop SubagentStop) ModeOrDefault() Mode {
	return cmp.Or(stop.Mode, ModeReport)
}

func (edit PostEdit) Enabled() bool {
	return edit.Mode != ModeOff
}

func (stop SubagentStop) overlaid(over SubagentStop) SubagentStop {
	return SubagentStop{Mode: cmp.Or(over.Mode, stop.Mode)}
}

func (edit PostEdit) overlaid(over PostEdit) PostEdit {
	return PostEdit{Mode: cmp.Or(over.Mode, edit.Mode)}
}
