package textalias

func aliasScopeCases() []sourceCase {
	return []sourceCase{
		{
			name: "branch assignment only inside its scope",
			stack: func() Stack[testValue] {
				outer, branch := aliasScopes(), aliasScopes()
				branch.Assign("msg", textValue("branch"), 5)
				return Stack[testValue]{outer, branch}
			},
			symbol: "msg", at: 10, want: "branch", wantOK: true,
		},
		{
			name: "after branch scope assignment is gone",
			stack: func() Stack[testValue] {
				outer, branch := aliasScopes(), aliasScopes()
				branch.Assign("msg", textValue("branch"), 5)
				_ = branch
				return Stack[testValue]{outer}
			},
			symbol: "msg", at: 10,
		},
		{
			name: "sibling branch assignment does not count",
			stack: func() Stack[testValue] {
				outer, branch, sibling := aliasScopes(), aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), 5)
				branch.Assign("msg", textValue("branch"), 10)
				_ = branch
				return Stack[testValue]{outer, sibling}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "inner assignment after test falls back to outer",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), 5)
				inner.Assign("msg", textValue("later"), 25)
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "hidden in inner scope",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), 5)
				inner.Hide("msg", 0)
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20,
		},
		{
			name: "nested scopes resolve outer when inner has no binding",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), 5)
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "outer", wantOK: true,
		},
		{
			name: "nested scopes pick inner assignment",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("msg", textValue("outer"), 5)
				inner.Assign("msg", textValue("inner"), 10)
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "inner", wantOK: true,
		},
		{
			name: "alias lookup returns outer scopes for nested alias",
			stack: func() Stack[testValue] {
				outer, inner := aliasScopes(), aliasScopes()
				outer.Assign("target", textValue("live"), 5)
				inner.Assign("msg", link("target", 10), 5)
				return Stack[testValue]{outer, inner}
			},
			symbol: "msg", at: 20, want: "live", wantOK: true,
		},
	}
}
