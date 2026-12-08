package subagent

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Host string

const (
	HostClaude   Host = "claude"
	HostCodex    Host = "codex"
	HostOpencode Host = "opencode"
	HostCursor   Host = "cursor"

	HostAntigravity Host = "antigravity"
)

type File struct {
	Name string
	Body []byte
}

type renderFunc func(agent knowledge.Subagent, body string, models TierModels) (File, error)

func withoutModels(
	render func(agent knowledge.Subagent, body string) (File, error),
) renderFunc {
	return func(agent knowledge.Subagent, body string, _ TierModels) (File, error) {
		return render(agent, body)
	}
}

func renderers() map[Host]renderFunc {
	return map[Host]renderFunc{
		HostClaude:   renderClaude,
		HostCodex:    withoutModels(renderCodex),
		HostOpencode: withoutModels(renderOpencode),
		HostCursor:   withoutModels(renderCursor),

		HostAntigravity: renderAntigravity,
	}
}

func Hosts() []Host {
	return slices.Sorted(maps.Keys(renderers()))
}

func Render(host Host, agent knowledge.Subagent, body string) (File, error) {
	return RenderWith(host, agent, body, nil)
}

func RenderWith(host Host, agent knowledge.Subagent, body string, models Models) (File, error) {
	render, ok := renderers()[host]
	if !ok {
		return File{}, fmt.Errorf("%w: %q", ErrUnknownHost, host)
	}
	if _, err := accessContract(agent.Access); err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	if _, err := claudeModel(agent.Tier); err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	if err := checkText(agent, body); err != nil {
		return File{}, err
	}
	return render(agent, loadLine(host, agent)+body, models[host])
}

func checkText(agent knowledge.Subagent, body string) error {
	if !utf8.ValidString(body) || !utf8.ValidString(agent.Description) {
		return fmt.Errorf("subagent %q: %w: invalid UTF-8", agent.ID, ErrUnsafeText)
	}
	if strings.ContainsAny(agent.Description, "\r\n") {
		return fmt.Errorf("subagent %q: %w: description has a line break", agent.ID, ErrUnsafeText)
	}
	return nil
}

func loadLine(host Host, agent knowledge.Subagent) string {
	ids := agent.Skills()
	if host == HostClaude || host == HostAntigravity {
		// These hosts inject preloads themselves; listing them again would load them twice.
		ids = slices.DeleteFunc(ids, func(id string) bool {
			return slices.Contains(agent.PreloadSkills, id)
		})
	}
	if len(ids) == 0 {
		return ""
	}
	return "Load these skills first when installed: `" + strings.Join(ids, "`, `") + "`.\n\n"
}
