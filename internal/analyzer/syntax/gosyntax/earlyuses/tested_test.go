package earlyuses

import (
	"fmt"
	"slices"
	"testing"
)

func TestCollect_ErrorTested(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want bool
	}{
		{name: "compared with nil from the left", body: "\tif nil == err {\n\t}", want: true},
		{name: "asked for its kind", body: "\t_ = errors.Is(err, ErrGone)", want: true},
		{name: "asked for its type", body: "\t_ = errors.As(err, &target)", want: true},
		{name: "wrapped", body: "\treturn fmt.Errorf(\"%s 100%%: %w\", id, err)", want: true},
		{name: "returned last", body: "\treturn err", want: true},
		{name: "only printed", body: "\treturn fmt.Errorf(\"%v\", err)"},
		{name: "only passed on", body: "\tlog(err)"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset, file := parse(t, "func f(id string) error {\n"+opened+"\tlog(user.Name)\n"+
				testCase.body+"\n}\n")
			var got []bool
			for _, use := range Collect(fset, file) {
				got = append(got, use.ErrorTested)
			}
			if want := []bool{testCase.want}; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("ErrorTested = %v, want %v", got, want)
			}
		})
	}
}

func TestCollect_BareReturn(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		tail string
		want bool
	}{
		{name: "the function returns its named error", tail: "\treturn", want: true},
		{name: "only a literal returns bare", tail: "\trun(func() { return })"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset, file := parse(t, "func f(id string) (err error) {\n"+opened+
				"\tlog(user.Name)\n"+testCase.tail+"\n}\n")
			var got []bool
			for _, use := range Collect(fset, file) {
				got = append(got, use.ErrorTested)
			}
			if want := []bool{testCase.want}; !slices.Equal(got, want) {
				t.Errorf("ErrorTested = %v, want %v", got, want)
			}
		})
	}
}
