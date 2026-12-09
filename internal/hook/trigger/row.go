package trigger

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Frequency uint8

const (
	EveryCall Frequency = iota
	OncePerSession
	OncePerAgent
	OncePerTurn
	OncePerWindow
	OncePerFile
	OncePerContent
	BlockThenRemind
)

type Action uint8

const (
	Context Action = iota
	Deny
	Mark
	Cleanup
	ResetTurn
	Warn
	Count
	Compact
)

type Marker struct {
	Session bool
	Name    string
}

type Tools struct {
	Claude string
	Codex  string
}

type Requires struct {
	ProjectDir   bool
	NoProjectDir bool
	Language     language.ID
	MCPCommand   string
	MCPName      string
	Skill        string
	NotDialect   string
	TurnHas      string
	TurnLacks    string
	SessionLacks string
}

type Emission struct {
	Text  string
	Key   string
	Block bool
}

type Row[Input Payload] struct {
	ID        string
	Event     string
	Mode      string
	Group     string
	Tools     Tools
	Requires  Requires
	Frequency Frequency
	Action    Action
	Timeout   int
	Window    time.Duration
	Calls     int
	Denies    int
	Tracker   bool
	// ClaudeOnly keeps an event with no tool matcher out of Codex, which has no such event.
	ClaudeOnly bool
	Mark       Marker
	Match      func(Input) bool
	Key        func(Input) string
	Produce    func(Input) (Emission, error)
	Remind     func(Input) (Emission, error)
	// Denial renders the deny text given the number of repeats still needed to pass.
	Denial func(Input, int) (Emission, error)
	Denied func(Input)
}

func (row Row[Input]) claimKey() string {
	if row.Group != "" {
		return row.Group
	}
	return row.ID
}

type (
	Payload interface {
		Agent() string
	}

	Facts interface {
		HasLanguage(language.ID) bool
		MCPName(command string) (string, bool)
		HasMCP(name string) bool
		SkillInstalled(id string) bool
		Hooks() hookcfg.Entry
	}

	Gates interface {
		OncePerSession(key string) bool
		OncePerWindow(key string, span time.Duration) bool
		WindowClaimed(key string, span time.Duration) bool
		OncePerTurn(key string) bool
		FirstEmission(key, content string) bool
		SessionClaimed(key string) bool
		TurnClaimed(key string) bool
		EmissionSeen(key, content string) bool
		BlockOrRemind(agent, key string, span time.Duration, calls int) marker.Verdict
		BumpCalls(agent string)
	}

	Denials interface {
		TakeDeny(key string, limit int) int
		SettleDenies(key string, limit int)
	}

	Flags interface {
		SessionHas(name string) bool
		TurnHas(name string) bool
		MarkSession(name string)
		MarkTurn(name string)
		Cleanup()
		Compact()
		ResetTurn()
	}

	Markers interface {
		Gates
		Flags
		Denials
	}
)

type Env struct {
	ProjectDir string
	Dialect    string
}
