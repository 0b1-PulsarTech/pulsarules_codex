package skillgate

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStore_LoadSave(t *testing.T) {
	t.Parallel()

	saved := State{
		Loaded:  []string{"commits"},
		Touched: map[string][]string{"go": {"/repo/a.go"}},
		Pending: map[string]Escalation{"go": {Skill: "go-style", Quote: "a.go:3 naming"}},
	}
	testCases := []struct {
		name  string
		setup func(t *testing.T, store Store)
		want  State
	}{
		{name: "missing file is a fresh state", setup: func(*testing.T, Store) {}},
		{
			name: "saved state round-trips",
			setup: func(t *testing.T, store Store) {
				t.Helper()
				if err := store.Save("s1", "", saved); err != nil {
					t.Fatalf("Save() error = %v", err)
				}
			},
			want: saved,
		},
		{
			name: "corrupt file is a fresh state",
			setup: func(t *testing.T, store Store) {
				t.Helper()
				if err := os.WriteFile(store.path("s1", ""), []byte("{"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			store := Store{Dir: t.TempDir()}
			testCase.setup(t, store)
			if got := store.Load("s1", ""); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Load() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestStore_PathSeparatesAgents(t *testing.T) {
	t.Parallel()

	store := Store{Dir: "/state"}
	main, sub := store.path("s1", ""), store.path("s1", "agent/../x")
	if main == sub || filepath.Dir(sub) != "/state" {
		t.Fatalf("paths %q and %q, want two files directly under /state", main, sub)
	}
	if filepath.Base(main) != StatePrefix+"main.s1" {
		t.Fatalf("main path = %q, want %q", filepath.Base(main), StatePrefix+"main.s1")
	}
}
