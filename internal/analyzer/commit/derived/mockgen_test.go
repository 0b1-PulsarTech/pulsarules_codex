package derived

import (
	"slices"
	"testing"
)

func TestMockgen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		head string
		want []Link
	}{
		{
			name: "source and destination resolve against the file directory",
			file: "svc/store.go",
			head: "package svc\n\n//go:generate mockgen -source=store.go -destination=mocks/s.go\n",
			want: []Link{{
				Sources: []string{"svc/store.go"},
				Outputs: []string{"svc/mocks/s.go"},
			}},
		},
		{
			name: "reflect mode takes the directive file as the source",
			file: "svc/doc.go",
			head: "//go:generate go run go.uber.org/mock/mockgen@v1.0.0 -destination mocks/m.go acme/svc Store\n",
			want: []Link{{Sources: []string{"svc/doc.go"}, Outputs: []string{"svc/mocks/m.go"}}},
		},
		{
			name: "a separate source file joins the directive file as a source",
			file: "svc/doc.go",
			head: "//go:generate mockgen -source=store.go -destination=mocks/s.go\n",
			want: []Link{{
				Sources: []string{"svc/doc.go", "svc/store.go"},
				Outputs: []string{"svc/mocks/s.go"},
			}},
		},
		{
			name: "a destination equal to the directive file derives nothing",
			file: "svc/service.go",
			head: "//go:generate mockgen -destination=service.go\n",
		},
		{
			name: "a destination equal to the source derives nothing",
			file: "svc/doc.go",
			head: "//go:generate mockgen -source=store.go -destination=store.go\n",
		},
		{
			name: "a directive without a destination derives nothing",
			file: "a.go",
			head: "//go:generate mockgen -source=a.go\n",
		},
		{
			name: "other generators are ignored",
			file: "a.go",
			head: "//go:generate stringer -type=T\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Mockgen(testCase.file, []byte(testCase.head))
			if !slices.EqualFunc(got, testCase.want, func(left, right Link) bool {
				return slices.Equal(left.Sources, right.Sources) &&
					slices.Equal(left.Outputs, right.Outputs)
			}) {
				t.Fatalf("Mockgen() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
