package transcript

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type Message struct {
	Session string
	Date    string
	Text    string
}

type entry struct {
	Type        string          `json:"type"`
	SessionID   string          `json:"sessionId"`
	Timestamp   string          `json:"timestamp"`
	IsMeta      bool            `json:"isMeta"`
	IsSidechain bool            `json:"isSidechain"`
	Origin      *origin         `json:"origin"`
	Message     json.RawMessage `json:"message"`
}

type origin struct {
	Kind string `json:"kind"`
}

type body struct {
	Content json.RawMessage `json:"content"`
}

func Read(dir, since string) ([]Message, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open transcripts: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	names, err := fs.Glob(root.FS(), "*.jsonl")
	if err != nil {
		return nil, fmt.Errorf("glob transcripts: %w", err)
	}
	var messages []Message
	for _, name := range names {
		found, readErr := readFile(root, name, since)
		if readErr != nil {
			return nil, readErr
		}
		messages = append(messages, found...)
	}
	return messages, nil
}

func readFile(root *os.Root, name, since string) (messages []Message, err error) {
	var file *os.File
	if file, err = root.Open(name); err != nil {
		return nil, fmt.Errorf("open transcript: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	decoder := json.NewDecoder(file)
	for {
		var line entry
		if decoder.Decode(&line) != nil {
			// EOF, or the partial last line of a transcript still being written.
			return messages, nil
		}
		if text, ok := line.humanText(); ok && line.onOrAfter(since) {
			messages = append(messages, Message{
				Session: line.SessionID, Date: line.Timestamp[:10], Text: text,
			})
		}
	}
}

func (line entry) onOrAfter(since string) bool {
	return len(line.Timestamp) >= len("2006-01-02") && line.Timestamp[:10] >= since
}

func (line entry) humanText() (string, bool) {
	if line.Type != "user" || line.IsMeta || line.IsSidechain {
		return "", false
	}
	if line.Origin != nil && line.Origin.Kind != "human" {
		return "", false
	}
	var msg body
	if err := json.Unmarshal(line.Message, &msg); err != nil {
		return "", false
	}
	return userText(msg.Content)
}
