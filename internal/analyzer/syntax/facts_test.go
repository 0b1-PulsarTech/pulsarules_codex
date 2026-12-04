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
