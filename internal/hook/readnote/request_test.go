package readnote

import (
	"slices"
	"testing"
)

func TestRequest_Reads(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		req  Request
		want []Read
	}{
		{
			name: "read whole",
			req:  Request{Tool: "Read", Path: "/w/a.go"},
			want: []Read{{Path: "/w/a.go", Start: 1}},
		},
		{
			name: "read from offset", req: Request{Tool: "Read", Path: "/w/a.go", Offset: 50},
			want: []Read{{Path: "/w/a.go", Start: 50}},
		},
		{
			name: "read with limit", req: Request{Tool: "Read", Path: "/w/a.go", Limit: 120},
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 120}},
		},
		{
			name: "cat",
			req:  Request{Tool: "Bash", Command: "cat a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1}},
		},
		{
			name: "cat flags and two files",
			req:  Request{Tool: "Bash", Command: "cat -n a.go /x/b.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1}, {Path: "/x/b.go", Start: 1}},
		},
		{name: "cat piped on", req: Request{Tool: "Bash", Command: "cat a.go | grep x", CWD: "/w"}},
		{name: "cat redirected", req: Request{Tool: "Bash", Command: "cat a.go > b.go", CWD: "/w"}},
		{
			name: "cd in a subshell that ended",
			req:  Request{Tool: "Bash", Command: "(cd sub; ls); cat a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1}},
		},
		{
			name: "cd then cat",
			req:  Request{Tool: "Bash", Command: "cd sub && cat a.go", CWD: "/w"},
			want: []Read{{Path: "/w/sub/a.go", Start: 1}},
		},
		{name: "cat of a variable", req: Request{Tool: "Bash", Command: "cat $F", CWD: "/w"}},
		{name: "other tool", req: Request{Tool: "Grep", Path: "/w/a.go"}},
		{name: "other command", req: Request{Tool: "Bash", Command: "go test ./...", CWD: "/w"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.req.Reads(); !slices.Equal(got, testCase.want) {
				t.Fatalf("Reads() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestRequest_Reads_SedAndHead(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		req  Request
		want []Read
	}{
		{
			name: "sed range", req: Request{Tool: "Bash", Command: "sed -n 1,400p a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 400}},
		},
		{
			name: "sed bounded",
			req:  Request{Tool: "Bash", Command: "sed -n '10,40p' a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 10, Count: 31}},
		},
		{
			name: "sed to end",
			req:  Request{Tool: "Bash", Command: "sed -n '20,$p' a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 20}},
		},
		{
			name: "sed print all",
			req:  Request{Tool: "Bash", Command: "sed -n p a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1}},
		},
		{
			name: "sed in place",
			req:  Request{Tool: "Bash", Command: "sed -i -n 1,9p a.go", CWD: "/w"},
		},
		{
			name: "head count", req: Request{Tool: "Bash", Command: "head -n 500 a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 500}},
		},
		{
			name: "head dash number",
			req:  Request{Tool: "Bash", Command: "head -40 a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 40}},
		},
		{
			name: "head default", req: Request{Tool: "Bash", Command: "head a.go", CWD: "/w"},
			want: []Read{{Path: "/w/a.go", Start: 1, Count: 10}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.req.Reads(); !slices.Equal(got, testCase.want) {
				t.Fatalf("Reads() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestRead_Span(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		read  Read
		total int
		want  int
	}{
		{name: "whole", read: Read{Start: 1}, total: 381, want: 381},
		{name: "range past the end", read: Read{Start: 1, Count: 400}, total: 381, want: 381},
		{name: "bounded", read: Read{Start: 10, Count: 31}, total: 381, want: 31},
		{name: "rest", read: Read{Start: 100}, total: 381, want: 282},
		{name: "start past the end", read: Read{Start: 500}, total: 381, want: 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.read.Span(testCase.total); got != testCase.want {
				t.Fatalf("Span(%d) = %d, want %d", testCase.total, got, testCase.want)
			}
		})
	}
}
