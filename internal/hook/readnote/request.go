package readnote

import (
	"path/filepath"
)

type Request struct {
	Tool    string
	Path    string
	Offset  int
	Limit   int
	Command string
	CWD     string
}

type Read struct {
	Path  string
	Start int
	// Count is the number of lines asked for; zero reads to the end of the file.
	Count int
}

func (req Request) Reads() []Read {
	switch req.Tool {
	case "Read":
		if req.Path == "" {
			return nil
		}
		return []Read{
			{Path: absolute(req.CWD, req.Path), Start: max(req.Offset, 1), Count: req.Limit},
		}
	case "Bash":
		return shellReads(req.Command, req.CWD)
	default:
		return nil
	}
}

func (read Read) Span(total int) int {
	left := max(total-read.Start+1, 0)
	if read.Count > 0 {
		return min(read.Count, left)
	}
	return left
}

func absolute(cwd, path string) string {
	if filepath.IsAbs(path) || cwd == "" {
		return filepath.Clean(path)
	}
	return filepath.Join(cwd, path)
}
