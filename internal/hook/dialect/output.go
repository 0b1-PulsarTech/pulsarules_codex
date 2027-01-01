package dialect

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const (
	Claude = "claude"
	Codex  = "codex"

	Antigravity = "antigravity"
	Opencode    = "opencode"
)

type hookOutput struct {
	HookSpecificOutput hookSpecific `json:"hookSpecificOutput"`
}

type hookSpecific struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext,omitempty"`
	Decision          string `json:"permissionDecision,omitempty"`
	DecisionReason    string `json:"permissionDecisionReason,omitempty"`
}

type stopBlock struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type Output struct {
	dialect  string
	event    string
	contexts []string
	denials  []string
	sent     []string
}

func NewOutput(dialect string) *Output {
	return &Output{dialect: dialect}
}

func (out *Output) Add(event, context string) {
	if out.event == "" {
		out.event = event
	}
	if !slices.Contains(out.contexts, context) {
		out.contexts = append(out.contexts, context)
	}
}

func (out *Output) Deny(event, reason string) {
	if out.event == "" {
		out.event = event
	}
	if !slices.Contains(out.denials, reason) {
		out.denials = append(out.denials, reason)
	}
}

func (out *Output) Take() ([]byte, error) {
	event, contexts, denials := out.event, out.contexts, out.denials
	out.event, out.contexts, out.denials, out.sent = "", nil, nil, nil
	if len(contexts) == 0 && len(denials) == 0 {
		return nil, nil
	}
	value := out.shape(event, contexts, denials)
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal hook output: %w", err)
	}
	out.sent = slices.Concat(contexts, denials)
	return append(encoded, '\n'), nil
}

func (out *Output) Delivered() string { return strings.Join(out.sent, "\n") }

func (out *Output) shape(event string, contexts, denials []string) any {
	if out.dialect == Antigravity {
		return antigravityValue(event, contexts, denials)
	}
	text := strings.Join(contexts, "\n\n")
	specific := hookSpecific{HookEventName: event, AdditionalContext: text}
	if len(denials) > 0 {
		specific.Decision = "deny"
		specific.DecisionReason = strings.Join(denials, "\n\n")
	}
	var value any = hookOutput{HookSpecificOutput: specific}
	if out.dialect == Codex && event == "Stop" {
		value = stopBlock{Decision: "block", Reason: text}
	}
	if event == "SubagentStop" && len(denials) > 0 {
		// The host reads a top-level decision here, not the PreToolUse permission pair.
		value = stopBlock{Decision: "block", Reason: strings.Join(denials, "\n\n")}
	}
	return value
}
