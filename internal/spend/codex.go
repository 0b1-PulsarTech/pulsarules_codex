package spend

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type codexLine struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Payload   struct {
		CWD       string `json:"cwd"`
		SessionID string `json:"session_id"`
		ThreadID  string `json:"thread_id"`
		Model     string `json:"model"`
		Usage     struct {
			Input      int64 `json:"input_tokens"`
			Cached     int64 `json:"cached_input_tokens"`
			CacheWrite int64 `json:"cache_write_input_tokens"`
			Output     int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"payload"`
}

func ReadCodex(dir, project string, since time.Time) (turns []Turn, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(dir); err != nil {
		return nil, fmt.Errorf("open codex sessions: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	var names []string
	names, err = fs.Glob(root.FS(), "*/*/*/*.jsonl")
	if err != nil {
		return nil, fmt.Errorf("glob codex sessions: %w", err)
	}
	project = resolved(project)
	for _, name := range names {
		found, readErr := readCodexFile(root, name, project, since)
		if readErr != nil {
			return nil, readErr
		}
		turns = append(turns, found...)
	}
	return turns, nil
}

func readCodexFile(
	root *os.Root, name, project string, since time.Time,
) (turns []Turn, err error) {
	var file *os.File
	if file, err = root.Open(name); err != nil {
		return nil, fmt.Errorf("open codex session: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	reader := bufio.NewReader(file)
	for {
		raw, readErr := reader.ReadBytes('\n')
		var entry codexLine
		// A line of another shape decodes to no type and is passed over.
		_ = json.Unmarshal(raw, &entry)
		if entry.Type == "session_meta" && resolved(entry.Payload.CWD) != project {
			return nil, nil
		}
		if turn, ok := entry.turn(since); ok {
			// Without a thread every session would be read as one conversation.
			turn.Thread = cmp.Or(turn.Thread, name)
			turns = append(turns, turn)
		}
		if errors.Is(readErr, io.EOF) {
			return turns, nil
		}
		if readErr != nil {
			return nil, fmt.Errorf("read codex session: %w", readErr)
		}
	}
}

func resolved(dir string) string {
	// A directory that is gone keeps the name it was recorded under.
	if target, err := filepath.EvalSymlinks(dir); err == nil {
		return target
	}
	return dir
}

func (entry codexLine) turn(since time.Time) (Turn, bool) {
	stamp, err := time.Parse(time.RFC3339, entry.Timestamp)
	if entry.Type != "token_usage_record" || err != nil || stamp.Before(since) {
		return Turn{}, false
	}
	used := entry.Payload.Usage
	return Turn{
		Session: entry.Payload.SessionID, Thread: entry.Payload.ThreadID, Agent: MainAgent,
		Day: stamp.Local().Format(time.DateOnly), Model: entry.Payload.Model,
		Tokens: Tokens{
			// Codex counts the cached part inside the input; the other fields keep them apart.
			Input:     used.Input - used.Cached - used.CacheWrite,
			CacheRead: used.Cached, CacheWrite: used.CacheWrite, Output: used.Output,
		},
	}, true
}
