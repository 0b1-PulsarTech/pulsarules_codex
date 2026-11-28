package ide

import "errors"

var (
	ErrClaudeMissing = errors.New("claude is not on PATH")
	ErrRemove        = errors.New("claude mcp remove failed")
)
