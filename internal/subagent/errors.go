package subagent

import "errors"

var (
	ErrUnknownHost   = errors.New("unknown subagent host")
	ErrUnknownTier   = errors.New("unknown subagent tier")
	ErrUnknownAccess = errors.New("unknown subagent access")
	ErrEmptyModel    = errors.New("subagent model id is empty")
	ErrUnknownTool   = errors.New("unknown subagent deny_tools entry")
	ErrUnsafeText    = errors.New(
		"subagent text is not valid UTF-8 or has a line break in the description",
	)
)
