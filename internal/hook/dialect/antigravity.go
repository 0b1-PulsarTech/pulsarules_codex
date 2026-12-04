package dialect

import "strings"

type antigravityDecision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type antigravityInject struct {
	InjectSteps []antigravityStep `json:"injectSteps"`
}

type antigravityStep struct {
	SystemMessage antigravityMessage `json:"systemMessage"`
}

type antigravityMessage struct {
	SystemMessage string `json:"systemMessage"`
}

func antigravityValue(event string, contexts, denials []string) any {
	text := strings.Join(contexts, "\n\n")
	switch event {
	case "SessionStart", "UserPromptSubmit":
		step := antigravityStep{SystemMessage: antigravityMessage{SystemMessage: text}}
		return antigravityInject{InjectSteps: []antigravityStep{step}}
	case "PreToolUse":
		if len(denials) > 0 {
			return antigravityDecision{Decision: "deny", Reason: strings.Join(denials, "\n\n")}
		}
		return antigravityDecision{Decision: "allow", Reason: text}
	case "Stop":
		return antigravityDecision{Decision: "continue", Reason: text}
	default:
		// PostToolUse answers only an empty object, so there is no channel for text.
		return nil
	}
}
