package skillrank

type Kind string

const (
	KindTrigger    Kind = "trigger"
	KindDispatch   Kind = "dispatch"
	KindVocabulary Kind = "vocabulary"
	KindExtension  Kind = "extension"
)

type Source string

const (
	SourcePrompt   Source = "prompt"
	SourceTurn     Source = "turn"
	SourceThinking Source = "thinking"
	SourceTool     Source = "tool"
	SourceFile     Source = "file"
)

type Signals struct {
	Prompt   string
	Turns    []string
	Tools    []string
	Files    []string
	Thinking string
}

type Options struct {
	Limit     int
	Floor     float64
	Languages []string
	Installed func(id string) bool
}

type Evidence struct {
	Kind   Kind
	Source Source
	Detail string
	Score  float64
}

type Pick struct {
	Skill    string
	Score    float64
	Evidence []Evidence
}
