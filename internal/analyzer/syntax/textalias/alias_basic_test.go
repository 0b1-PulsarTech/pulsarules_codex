package textalias

func aliasBasicCases() []sourceCase {
	return []sourceCase{
		{
			name: "assign before test",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("not found"), Span{1, 5})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 10, want: "not found", wantOK: true,
		},
		{
			name: "reassign in same block takes the last before test",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("first"), Span{1, 5})
				scope.Assign("msg", textValue("second"), Span{6, 9})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 10, want: "second", wantOK: true,
		},
		{
			name: "reassign to non text before test stops",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("first"), Span{1, 5})
				scope.Assign("msg", textValue(""), Span{6, 9})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 10,
		},
		{
			name: "assignment after test does not count",
			stack: func() Stack[testValue] {
				scope := aliasScopes()
				scope.Assign("msg", textValue("missed"), Span{11, 15})
				return Stack[testValue]{scope}
			},
			symbol: "msg", at: 10,
		},
	}
}
