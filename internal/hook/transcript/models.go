package transcript

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Turn struct {
	Role Role
	Text string
}

type Tail struct {
	Turns     []Turn
	Tools     []string
	LastTool  string
	Exts      []string
	Thinking  []string
	BytesRead int
}

type collector struct {
	tail Tail
}

func (col *collector) turn(role Role, text string) {
	if text == "" {
		return
	}
	if role == RoleUser && !isMachineText(text) {
		col.tail.LastTool = ""
	}
	col.tail.Turns = append(col.tail.Turns, Turn{Role: role, Text: text})
}

func (col *collector) tool(name string) {
	if name != "" {
		col.tail.LastTool = name
	}
	col.tail.Tools = appendUnique(col.tail.Tools, name)
}

func (col *collector) path(path string) {
	col.tail.Exts = appendUnique(col.tail.Exts, extensionOf(path))
}

func (col *collector) thinking(text string) {
	if text == "" {
		return
	}
	col.tail.Thinking = append(col.tail.Thinking, text)
}

func (col *collector) reset() {
	col.tail = Tail{}
}
