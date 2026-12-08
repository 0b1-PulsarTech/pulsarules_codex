package maploops

import "testing"

func TestCollect_Sinks(t *testing.T) {
	t.Parallel()

	runCollect(t, []collectCase{
		{
			name: "joined into a string",
			src: "func label(m map[string]int) string {\n\tvar parts []string\n" +
				"\tfor k := range m {\n\t\tparts = append(parts, k)\n\t}\n" +
				"\treturn strings.Join(parts, \",\")\n}\n",
			want: []string{"5 m map parts sorted=false leak=join"},
		},
		{
			name: "written through an encoder",
			src: "func dump(w io.Writer, m map[string]int) error {\n\tvar rows []string\n" +
				"\tfor k := range m {\n\t\trows = append(rows, k)\n\t}\n" +
				"\treturn json.NewEncoder(w).Encode(rows)\n}\n",
			want: []string{"5 m map rows sorted=false leak=write"},
		},
		{
			name: "ranging the collected slice into a writer",
			src: "func dump(w io.Writer, m map[string]int) {\n\tvar keys []string\n" +
				"\tfor k := range m {\n\t\tkeys = append(keys, k)\n\t}\n" +
				"\tfor _, k := range keys {\n\t\tfmt.Fprintln(w, k)\n\t}\n}\n",
			want: []string{"5 m map keys sorted=false leak=write"},
		},
		{
			name: "named result returned bare",
			src: "func keysOf(m map[string]int) (out []string) {\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn\n}\n",
			want: []string{"4 m map out sorted=false leak=return"},
		},
		{
			name: "collected slice that never escapes",
			src: "func total(m map[string]int) int {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn len(out)\n}\n",
			want: []string{"5 m map out sorted=false leak="},
		},
		{
			name: "slice handed to a constructor may be ordered there",
			src: "func f(m map[string]int) Set {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn NewSet(out...)\n}\n",
			want: []string{"5 m map out sorted=false leak="},
		},
		{
			name: "slice inside a composite literal still leaks",
			src: "func f(m map[string]int) Result {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn Result{Items: out}\n}\n",
			want: []string{"5 m map out sorted=false leak=return"},
		},
	})
}
