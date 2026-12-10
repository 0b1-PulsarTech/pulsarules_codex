package command

import "errors"

var (
	ErrUsage = errors.New("usage error")
	// The command could not reach a verdict (a missing tool, an untrusted step); main exits 2.
	ErrUnjudged = errors.New("could not judge")
)
