package spend

import (
	"encoding/json"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
)

type ToolResult struct {
	Tool     string
	Commands []string
	Bytes    int64
}

type use struct {
	id       string
	tool     string
	commands []string
	outputs  []string
}

type useRef struct {
	turn int
	use  use
}

func (block contentBlock) command() string {
	var input struct {
		Command string `json:"command"`
	}
	if block.Name != "Bash" || json.Unmarshal(block.Input, &input) != nil {
		return ""
	}
	return input.Command
}

func shellCommands(command string) (stages, outputs []string) {
	cmds := shellcmd.Commands(command)
	for idx, cmd := range cmds {
		words := shellcmd.Effective(cmd.Words)
		if len(words) == 0 || slices.Contains([]string{"cd", "export", "set", "unset"}, words[0]) {
			continue
		}
		name := filepath.Base(words[0])
		stages = append(stages, name)
		if idx+1 == len(cmds) || !cmds[idx+1].Piped {
			outputs = append(outputs, name)
		}
	}
	return stages, outputs
}

func (block contentBlock) toUse() use {
	stages, outputs := shellCommands(block.command())
	return use{id: block.ID, tool: block.Name, commands: stages, outputs: outputs}
}

type resultBlock struct {
	Type    string          `json:"type"`
	UseID   string          `json:"tool_use_id"`
	Content json.RawMessage `json:"content"`
}

func (block resultBlock) size() int64 {
	var text string
	if json.Unmarshal(block.Content, &text) == nil {
		return int64(len(text))
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(block.Content, &parts) != nil {
		return 0
	}
	var total int64
	for _, part := range parts {
		total += int64(len(part.Text))
	}
	return total
}

func (entry line) resultBlocks() []resultBlock {
	var msg struct {
		Content []resultBlock `json:"content"`
	}
	if entry.Type != "user" || json.Unmarshal(entry.Message, &msg) != nil {
		return nil
	}
	return msg.Content
}

func (state *reading) addResults(entry line) {
	for _, block := range entry.resultBlocks() {
		ref, known := state.uses[block.UseID]
		if block.Type != "tool_result" || !known {
			continue
		}
		turn := &state.turns[ref.turn]
		turn.Results = append(turn.Results, ToolResult{
			Tool: ref.use.tool, Commands: ref.use.outputs, Bytes: block.size(),
		})
	}
}

func (state *reading) register(index int, uses []use) {
	for _, one := range uses {
		state.uses[one.id] = useRef{turn: index, use: one}
	}
}

type held struct {
	key   string
	bytes int64
}

func byteShares(turn Turn, by Dimension) []held {
	var out []held
	for _, result := range turn.Results {
		switch by {
		case BySession:
			out = append(out, held{turn.Session, result.Bytes})
		case ByAgent:
			out = append(out, held{turn.Agent, result.Bytes})
		case ByTool:
			out = append(out, held{result.Tool, result.Bytes})
		case ByCommand:
			out = append(out, splitBytes(result)...)
		case BySkill:
		}
	}
	return out
}

func splitBytes(result ToolResult) []held {
	count := int64(len(result.Commands))
	if count == 0 && result.Tool == "Bash" {
		return []held{{noCommand, result.Bytes}}
	}
	if count == 0 {
		return nil
	}
	out := make([]held, count)
	for idx, word := range result.Commands {
		out[idx] = held{word, result.Bytes / count}
	}
	out[0].bytes += result.Bytes % count
	return out
}
