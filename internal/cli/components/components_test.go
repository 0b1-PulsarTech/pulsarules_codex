package components

import (
	"errors"
	"testing"
)

func TestResolve(t *testing.T) {
	t.Parallel()

	all := Set{Skills: true, Hooks: true, MCP: true, Subagents: true, Rules: true, GitHooks: true}
	testCases := []struct {
		name    string
		listed  []string
		dropped []string
		want    Set
		wantErr error
	}{
		{name: "default is every component", want: all},
		{
			name:   "only hooks",
			listed: []string{"hooks"},
			want:   Set{Hooks: true, Listed: true},
		},
		{
			name:   "several parts",
			listed: []string{"mcp", "subagents", "git-hooks"},
			want:   Set{MCP: true, Subagents: true, GitHooks: true, Listed: true},
		},
		{
			name:    "no-x flags subtract from the default",
			dropped: []string{"hooks", "mcp"},
			want:    Set{Skills: true, Subagents: true, Rules: true, GitHooks: true},
		},
		{
			name:    "a listed part that is also dropped contradicts",
			listed:  []string{"hooks", "mcp"},
			dropped: []string{"mcp"},
			wantErr: ErrConflict,
		},
		{
			name:    "a dropped part outside the list is no conflict",
			listed:  []string{"hooks"},
			dropped: []string{"mcp"},
			want:    Set{Hooks: true, Listed: true},
		},
		{
			name:    "unknown part",
			listed:  []string{"hooks", "bogus"},
			wantErr: ErrUnknown,
		},
		{
			name:    "empty list installs nothing",
			listed:  []string{},
			wantErr: ErrEmpty,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Resolve(testCase.listed, testCase.dropped)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Resolve error = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Errorf("Resolve = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
