package syntax

import "testing"

func TestExit_TravelsWithElse(t *testing.T) {
	t.Parallel()

	kept := Else{Line: 4, Exit: Exit{Line: 5, Kind: ExitReturn, Token: "return"}}
	dropped := Else{Line: 12, Exit: Exit{Line: 13, Kind: ExitPanic, Token: "panic"}}
	testCases := []struct {
		name    string
		partial []Span
		want    []Else
	}{
		{name: "no partial keeps the exit line", want: []Else{kept, dropped}},
		{
			name:    "partial span drops the else with its exit",
			partial: []Span{{Line: 12, EndLine: 12}},
			want:    []Else{kept},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &File{Elses: []Else{kept, dropped}, Partial: testCase.partial}
			got, _ := file.Trimmed()
			if len(got.Elses) != len(testCase.want) {
				t.Fatalf("Elses = %+v, want %+v", got.Elses, testCase.want)
			}
			for idx, want := range testCase.want {
				if got.Elses[idx] != want {
					t.Fatalf("Elses[%d] = %+v, want %+v", idx, got.Elses[idx], want)
				}
			}
		})
	}
}

func TestFile_TrimmedCallFacts(t *testing.T) {
	t.Parallel()

	file := &File{
		Partial:    []Span{{Line: 12, EndLine: 13}},
		Signatures: []Signature{{Name: "kept", Line: 2}, {Name: "dropped", Line: 12}},
		Calls: []Call{
			{Name: "kept", Line: 3, EndLine: 3},
			{Name: "spans", Line: 10, EndLine: 14},
			{Name: "dropped", Line: 13, EndLine: 13},
		},
		Refs:   []Ref{{Name: "kept", Line: 4}, {Name: "dropped", Line: 12}},
		Fields: []Field{{Name: "kept", Line: 5}, {Name: "dropped", Line: 13}},
	}
	got, _ := file.Trimmed()
	if len(got.Signatures) != 1 || len(got.Calls) != 1 || len(got.Refs) != 1 ||
		len(got.Fields) != 1 {
		t.Fatalf("Trimmed() = %+v, want one kept fact per family", got)
	}
	if got.Calls[0].Name != "kept" {
		t.Fatalf("Trimmed() kept call %q, want kept", got.Calls[0].Name)
	}
	if len(file.Calls) != 3 {
		t.Fatalf("Trimmed() changed the source file: %d calls", len(file.Calls))
	}
}
