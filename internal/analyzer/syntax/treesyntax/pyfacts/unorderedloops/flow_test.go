package unorderedloops

import (
	"slices"
	"testing"
)

const unsorted = "3 items set out sorted=false leak="

func TestCollect_Flow(t *testing.T) {
	t.Parallel()

	head := func(extra ...string) []string {
		return slices.Concat([]string{
			"def f(items: set[str]):", "    out = []", "    for item in items:",
			"        out.append(item)",
		}, extra)
	}
	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "returned unsorted",
			lines: head("    return out"),
			want:  []string{unsorted + "return"},
		},
		{
			name:  "sorted in place before the return",
			lines: head("    out.sort()", "    return out"),
			want:  []string{"3 items set out sorted=true leak=return"},
		},
		{
			name:  "reassigned from sorted before the return",
			lines: head("    out = sorted(out)", "    return out"),
			want:  []string{"3 items set out sorted=true leak=return"},
		},
		{
			name:  "sorted inside the return",
			lines: head("    return sorted(out)"),
			want:  []string{unsorted + ""},
		},
		{
			name:  "joined without a sort",
			lines: head("    return ','.join(out)"),
			want:  []string{unsorted + "join"},
		},
		{
			name:  "written without a sort",
			lines: head("    handle.write(out)"),
			want:  []string{unsorted + "write"},
		},
		{
			name:  "printed without a sort",
			lines: head("    print(out)"),
			want:  []string{unsorted + "write"},
		},
		{
			name:  "yielded without a sort",
			lines: head("    yield out"),
			want:  []string{unsorted + "return"},
		},
		{
			name:  "collected but never leaked",
			lines: head("    return len(out)"),
			want:  []string{unsorted + ""},
		},
		{
			name:  "sort after the leak does not count",
			lines: head("    handle.write(out)", "    out.sort()"),
			want:  []string{unsorted + "write"},
		},
	}
	runCases(t, testCases)
}

func TestCollect_Collectors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name: "extend collects",
			lines: []string{
				"def f(items: set[str]):", "    out = []", "    for item in items:",
				"        out.extend([item])", "    return out",
			},
			want: []string{unsorted + "return"},
		},
		{
			name: "plus-equals a list collects",
			lines: []string{
				"def f(items: set[str]):", "    out = []", "    for item in items:",
				"        out += [item]", "    return out",
			},
			want: []string{unsorted + "return"},
		},
		{
			name: "attribute target",
			lines: []string{
				"def f(self, items: set[str]):", "    for item in items:",
				"        self.out.append(item)", "    return self.out",
			},
			want: []string{"2 items set self.out sorted=false leak=return"},
		},
	}
	runCases(t, testCases)
}

func TestCollect_Exempt(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name: "sum is order insensitive",
			lines: []string{
				"def f(items: set[int]):", "    total = 0", "    for item in items:",
				"        total += item", "    return total",
			},
		},
		{
			name: "building another set",
			lines: []string{
				"def f(items: set[int]):", "    out = set()", "    for item in items:",
				"        out.add(item)", "    return out",
			},
		},
		{
			name: "list declared inside the loop",
			lines: []string{
				"def f(items: set[int]):", "    for item in items:", "        row = []",
				"        row.append(item)", "        print(len(row))",
			},
		},
		{
			name: "append then break keeps one element",
			lines: []string{
				"def f(items: set[int]):", "    out = []", "    for item in items:",
				"        out.append(item)", "        break", "    return out",
			},
		},
		{
			name: "loop at module level is not a function",
			lines: []string{
				"out = []", "for item in {1, 2}:", "    out.append(item)",
			},
		},
	}
	runCases(t, testCases)
}
