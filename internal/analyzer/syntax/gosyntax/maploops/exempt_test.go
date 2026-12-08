package maploops

import "testing"

func TestCollect_Exempt(t *testing.T) {
	t.Parallel()

	const tail = "\t\tout = append(out, k)\n\t}\n\treturn out\n}\n"
	runCollect(t, []collectCase{
		{
			name: "slice is ordered",
			src: "func f(m []string) []string {\n\tvar out []string\n" +
				"\tfor _, k := range m {\n" + tail,
		},
		{
			name: "unknown type is skipped",
			src: "func f(m other.Bag) []string {\n\tvar out []string\n" +
				"\tfor k := range m {\n" + tail,
		},
		{
			name: "sum is order insensitive",
			src: "func f(m map[string]int) int {\n\ttotal := 0\n" +
				"\tfor _, v := range m {\n\t\ttotal += v\n\t}\n\treturn total\n}\n",
		},
		{
			name: "building another map is order insensitive",
			src: "func f(m map[string]int) map[int][]string {\n\tout := map[int][]string{}\n" +
				"\tfor k, v := range m {\n\t\tout[v] = append(out[v], k)\n\t}\n\treturn out\n}\n",
		},
		{
			name: "min and max are order insensitive",
			src: "func f(m map[string]int) int {\n\tbest := 0\n" +
				"\tfor _, v := range m {\n\t\tbest = max(best, v)\n\t}\n\treturn best\n}\n",
		},
		{
			name: "slice declared inside the loop",
			src: "func f(m map[string][]int) int {\n\tn := 0\n" +
				"\tfor _, v := range m {\n\t\tvar row []int\n\t\trow = append(row, v...)\n" +
				"\t\tn += len(row)\n\t}\n\treturn n\n}\n",
		},
	})
}

func TestCollect_SingleAppend(t *testing.T) {
	t.Parallel()

	runCollect(t, []collectCase{
		{
			name: "append then break keeps at most one element",
			src: "func f(m map[string]int) []error {\n\tvar errs []error\n" +
				"\tfor k := range m {\n\t\tif k == \"\" {\n\t\t\terrs = append(errs, nil)\n" +
				"\t\t\tbreak\n\t\t}\n\t}\n\treturn errs\n}\n",
		},
		{
			name: "append then return keeps at most one element",
			src: "func f(m map[string]int) []error {\n\tvar errs []error\n" +
				"\tfor k := range m {\n\t\terrs = append(errs, nil)\n\t\treturn errs\n\t}\n" +
				"\treturn errs\n}\n",
		},
		{
			name: "break before the append does not stop it",
			src: "func f(m map[string]int) []string {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tif k == \"\" {\n\t\t\tbreak\n\t\t}\n" +
				"\t\tout = append(out, k)\n\t}\n\treturn out\n}\n",
			want: []string{"5 m map out sorted=false leak=return"},
		},
	})
}
