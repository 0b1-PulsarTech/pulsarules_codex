package scopebuild

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Builder struct {
	scopes []syntax.Scope
	frames []frame
	seq    int
}

type frame struct {
	line    int
	id      int
	isBlind bool
}

func (builder *Builder) Enter(line int) {
	builder.frames = append(builder.frames, frame{line: line})
}

func (builder *Builder) EnterBlind() {
	builder.frames = append(builder.frames, frame{isBlind: true})
}

func (builder *Builder) Leave() {
	builder.frames = builder.frames[:len(builder.frames)-1]
}

func (builder *Builder) Declare(name string, line int) {
	if strings.Trim(name, "_") == "" || len(builder.frames) == 0 {
		return
	}
	top := len(builder.frames) - 1
	if builder.frames[top].isBlind {
		return
	}
	if builder.frames[top].id == 0 {
		builder.emit(top)
	}
	scope := &builder.scopes[builder.frames[top].id-1]
	isHeld := func(held syntax.ScopeName) bool { return held.Name == name }
	if slices.ContainsFunc(scope.Names, isHeld) {
		return
	}
	builder.seq++
	scope.Names = append(scope.Names, syntax.ScopeName{Name: name, Line: line, Seq: builder.seq})
}

func (builder *Builder) emit(top int) {
	parent := 0
	for idx := top - 1; idx >= 0 && parent == 0; idx-- {
		parent = builder.frames[idx].id
	}
	builder.scopes = append(builder.scopes, syntax.Scope{
		ID: len(builder.scopes) + 1, Parent: parent, Line: builder.frames[top].line,
	})
	builder.frames[top].id = len(builder.scopes)
}

func (builder *Builder) Scopes() []syntax.Scope { return builder.scopes }
