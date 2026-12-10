package spend

import "encoding/json"

type Tokens struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
}

func (tokens Tokens) Total() int64 {
	return tokens.Input + tokens.Output + tokens.CacheRead + tokens.CacheWrite
}

func (tokens Tokens) add(other Tokens) Tokens {
	return Tokens{
		Input:      tokens.Input + other.Input,
		Output:     tokens.Output + other.Output,
		CacheRead:  tokens.CacheRead + other.CacheRead,
		CacheWrite: tokens.CacheWrite + other.CacheWrite,
	}
}

func (tokens Tokens) maxed(other Tokens) Tokens {
	return Tokens{
		Input:      max(tokens.Input, other.Input),
		Output:     max(tokens.Output, other.Output),
		CacheRead:  max(tokens.CacheRead, other.CacheRead),
		CacheWrite: max(tokens.CacheWrite, other.CacheWrite),
	}
}

type Turn struct {
	Session string
	Agent   string
	Day     string
	Tokens  Tokens
	Tools   []string
	Skills  []string
}

type line struct {
	Type      string          `json:"type"`
	SessionID string          `json:"sessionId"`
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message"`
}

type assistant struct {
	ID      string         `json:"id"`
	Usage   usage          `json:"usage"`
	Content []contentBlock `json:"content"`
}

type usage struct {
	Input      int64 `json:"input_tokens"`
	Output     int64 `json:"output_tokens"`
	CacheRead  int64 `json:"cache_read_input_tokens"`
	CacheWrite int64 `json:"cache_creation_input_tokens"`
}

type contentBlock struct {
	Type  string          `json:"type"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

func (block contentBlock) skillName() string {
	var input struct {
		Skill string `json:"skill"`
	}
	if block.Name != "Skill" || json.Unmarshal(block.Input, &input) != nil {
		return ""
	}
	return input.Skill
}
