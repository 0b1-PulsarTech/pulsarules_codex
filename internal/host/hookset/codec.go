package hookset

import (
	"encoding/json"
	"fmt"
)

type (
	commandFields Command
	groupFields   Group
)

func (cmd *Command) UnmarshalJSON(raw []byte) error {
	var fields commandFields
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("decode hook command: %w", err)
	}
	extra, err := splitExtras(raw, "type", "command", "timeout")
	if err != nil {
		return fmt.Errorf("decode hook command: %w", err)
	}
	fields.Extra = extra
	*cmd = Command(fields)
	return nil
}

func (cmd Command) MarshalJSON() ([]byte, error) {
	known, err := json.Marshal(commandFields(cmd))
	if err != nil {
		return nil, fmt.Errorf("encode hook command: %w", err)
	}
	return joinExtras(known, cmd.Extra)
}

func (group *Group) UnmarshalJSON(raw []byte) error {
	var fields groupFields
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("decode hook group: %w", err)
	}
	extra, err := splitExtras(raw, "matcher", "hooks")
	if err != nil {
		return fmt.Errorf("decode hook group: %w", err)
	}
	fields.Extra = extra
	*group = Group(fields)
	return nil
}

func (group Group) MarshalJSON() ([]byte, error) {
	known, err := json.Marshal(groupFields(group))
	if err != nil {
		return nil, fmt.Errorf("encode hook group: %w", err)
	}
	return joinExtras(known, group.Extra)
}
