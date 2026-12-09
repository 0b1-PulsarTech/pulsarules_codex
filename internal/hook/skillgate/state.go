package skillgate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const StatePrefix = "skill-gate-"

type Escalation struct {
	Skill string `json:"skill"`
	Quote string `json:"quote"`
}

type State struct {
	Loaded  []string              `json:"loaded,omitempty"`
	Warned  []string              `json:"warned,omitempty"`
	Lines   map[string]int        `json:"lines,omitempty"`
	Pending map[string]Escalation `json:"pending,omitempty"`
}

// simplification: parallel tool calls of one agent can race on its file, and the last
// write wins. Upgrade path: a lock around load and save, as the marker package has.
type Store struct {
	Dir string
}

func (store Store) path(session, agent string) string {
	const keyBytes = 8
	key := "main"
	if agent != "" {
		sum := sha256.Sum256([]byte(agent))
		key = hex.EncodeToString(sum[:keyBytes])
	}
	return filepath.Join(store.Dir, StatePrefix+key+"."+session)
}

func (store Store) Load(session, agent string) State {
	var state State
	body, err := disk.ReadOptional(store.path(session, agent))
	if err != nil || len(body) == 0 || json.Unmarshal(body, &state) != nil {
		return State{}
	}
	return state
}

func (store Store) Save(session, agent string, state State) error {
	body, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode skill gate state: %w", err)
	}
	if err = disk.WriteFileAtomic(store.path(session, agent), body, 0o600); err != nil {
		return fmt.Errorf("save skill gate state: %w", err)
	}
	return nil
}
