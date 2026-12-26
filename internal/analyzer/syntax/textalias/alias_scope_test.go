package textalias

func aliasScopeCases() []sourceCase {
	return []sourceCase{
		{
			name: "branch assignment only inside its scope",
			stack: func() Stack[testValue] {
				outer, branch := aliasScopes(), aliasScopes()
				branch.Assign("msg", textValue("branch"), Span{1, 5})
				return Stack[testValue]{outer, branch}
			},
			symbol: "msg", at: 10, want: "branch", wantOK: true,
		},
		{
			name: "after branch scope assignment is gone",
			stack: func() Stack[testValue] {
				outer, branch := aliasScopes(), aliasScopes()
				branch.Assign("msg", textValue("branch"), Span{1, 5})
				_ = branch
				return Stack[testValue]{outer}
			},
			symbol: "msg", at: 10,
		},
		{
			name: "sibling branch assignment does not count",
			stack: func() Stack[testValue] {
				outer, branch, sibling := aliasScopes(), aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), Span{1, 5})
				branch.Assign("msg", textValue("branch"), Span{6, 10})
				_ = branch
				return Stack[testValue]{outer, sibling}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "inner assignment after test falls back to outer",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), Span{1, 5})
				inner.Assign("msg", textValue("later"), Span{21, 25})
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "hidden in inner scope",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), Span{1, 5})
				inner.Hide("msg", Span{})
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20,
		},
		{
			name: "hide span hides only inside",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("outer"), Span{1, 5})
				scope.Hide("msg", Span{10, 20})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 15,
		},
		{
			name: "hide span ends",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("outer"), Span{1, 5})
				scope.Hide("msg", Span{10, 20})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 25, want: "outer", wantOK: true,
		},
		{
			name: "nested scopes resolve outer when inner has no binding",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), Span{1, 5})
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "nested scopes pick inner assignment",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), Span{1, 5})
				inner.Assign("msg", textValue("inner"), Span{6, 10})
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "inner", wantOK: true,
		},
		{
			name: "cycle a to b to a returns not found",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("a", link("b", 10), Span{1, 5})
				scope.Assign("b", link("a", 10), Span{6, 10})
				return Stack[testValue]{scope}
			},
			symbol: "a", at: 20,
		},
	}
}
