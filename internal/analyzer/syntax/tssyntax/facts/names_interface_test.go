package facts

import (
	"slices"
	"testing"
)

func TestNameInterfaces(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "an interface with a method is a port",
			text: "export interface Store { load(id: string): Item }\n",
			want: []string{"Store"},
		},
		{
			name: "a call signature member is a port",
			text: "interface Handler { (event: Event): void }\n",
			want: []string{"Handler"},
		},
		{
			name: "a property-only interface is a data shape",
			text: "interface Props { size: number; label?: string }\n",
		},
		{
			name: "classes, aliases and enums are not interfaces",
			text: "class Box { grow() {} }\ntype Fn = () => void;\nenum Mode { On }\n",
		},
		{
			name: "an empty interface is not a port",
			text: "interface Marker {}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, found := range roleNamesOf(t, testCase.text) {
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
