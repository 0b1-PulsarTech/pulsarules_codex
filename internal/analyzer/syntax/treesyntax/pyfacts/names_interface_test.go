package pyfacts

import (
	"slices"
	"testing"
)

func TestCollect_InterfaceNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "a Protocol class is an interface",
			lines: []string{"class Store(Protocol):", "    def load(self): ..."},
			want:  []string{"Store"},
		},
		{
			name:  "a qualified Protocol and a generic Protocol are interfaces",
			lines: []string{"class Reader(typing.Protocol): ...", "class Box(Protocol[T]): ..."},
			want:  []string{"Reader", "Box"},
		},
		{
			name:  "an ABC class is an interface",
			lines: []string{"class Repo(ABC): ...", "class Repo2(abc.ABC): ..."},
			want:  []string{"Repo", "Repo2"},
		},
		{
			name:  "an ABCMeta metaclass is an interface",
			lines: []string{"class Repo(metaclass=ABCMeta): ..."},
			want:  []string{"Repo"},
		},
		{
			name: "a plain class and an error class are not interfaces",
			lines: []string{
				"class Plain: ...", "class Boom(Exception): ...", "class Sub(Base): ...",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, found := range collect(t, testCase.lines...).Names {
				if found.Interface {
					got = append(got, found.Name)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("interfaces %q, want %q", got, testCase.want)
			}
		})
	}
}
