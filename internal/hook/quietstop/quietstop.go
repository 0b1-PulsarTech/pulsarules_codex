package quietstop

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/transcript"
)

func pauseWords() []string {
	return []string{
		"pause", "pare", "para", "stop", "espera", "wait", "hold", "later", "depois",
	}
}

type Turn struct {
	Transcript string
	// A host with no transcript says what the user last wrote.
	Prompt string
	Reply  string
}

func Yields(turn Turn) bool {
	transcriptPath, lastReply := turn.Transcript, turn.Reply
	const askUserQuestionTool, tailTurns = "AskUserQuestion", 8
	var tail transcript.Tail
	if transcriptPath != "" {
		// An unreadable transcript counts as "no", so the Stop hook keeps its normal output.
		tail, _ = transcript.Read(transcriptPath, tailTurns)
	}
	if lastReply == "" {
		lastReply = tail.LastText(transcript.RoleAssistant)
	}
	return tail.LastTool == askUserQuestionTool || endsInQuestion(lastReply) ||
		isPauseRequest(cmp.Or(turn.Prompt, tail.LastText(transcript.RoleUser)))
}

func endsInQuestion(text string) bool {
	trimmed := strings.TrimRight(text, " \t\r\n*_`~)]>\"'")
	return strings.HasSuffix(trimmed, "?")
}

func isPauseRequest(text string) bool {
	const maxPauseWords = 4
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 || len(words) > maxPauseWords {
		return false
	}
	return slices.Contains(pauseWords(), strings.Trim(words[0], ".,!?;:\"'"))
}
