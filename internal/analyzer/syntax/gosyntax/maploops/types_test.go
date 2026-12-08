package maploops

import "testing"

func TestCollect_RangedTypes(t *testing.T) {
	t.Parallel()

	const tail = "\t\tout = append(out, k)\n\t}\n\treturn out\n}\n"
	const flagged = "sorted=false leak=return"
	runCollect(t, []collectCase{
		{
			name: "local made map",
			src: "func f() []string {\n\tm := make(map[string]int)\n\tvar out []string\n" +
				"\tfor k := range m {\n" + tail,
			want: []string{"6 m map out " + flagged},
		},
		{
			name: "local map literal",
			src: "func f() []string {\n\tm := map[string]bool{}\n\tvar out []string\n" +
				"\tfor k := range m {\n" + tail,
			want: []string{"6 m map out " + flagged},
		},
		{
			name: "named map type",
			src: "type Index map[string]int\n\nfunc f(m Index) []string {\n\tvar out []string\n" +
				"\tfor k := range m {\n" + tail,
			want: []string{"7 m map out " + flagged},
		},
		{
			name: "struct field map through the receiver",
			src: "type Store struct{ items map[string]int }\n\n" +
				"func (s *Store) Names() []string {\n\tvar out []string\n" +
				"\tfor k := range s.items {\n" + tail,
			want: []string{"7 s.items map out " + flagged},
		},
		{
			name: "function result map",
			src: "func load() map[string]int { return nil }\n\nfunc f() []string {\n" +
				"\tm := load()\n\tvar out []string\n\tfor k := range m {\n" + tail,
			want: []string{"8 m map out " + flagged},
		},
		{
			name: "maps.Keys iterator",
			src: "func f(m map[string]int) []string {\n\tvar out []string\n" +
				"\tfor k := range maps.Keys(m) {\n" + tail,
			want: []string{"5 maps.Keys(m) map out " + flagged},
		},
		{
			name: "map of slices value",
			src: "func f(m map[string][]string) []string {\n\tvar out []string\n" +
				"\tfor _, vs := range m {\n\t\tout = append(out, vs...)\n\t}\n\treturn out\n}\n",
			want: []string{"5 m map out " + flagged},
		},
		{
			name: "closure body is its own function",
			src: "func f(m map[string]int) func() []string {\n\treturn func() []string {\n" +
				"\t\tvar out []string\n\t\tfor k := range m {\n\t" + tail + "}\n",
			want: []string{"6 m map out " + flagged},
		},
	})
}
