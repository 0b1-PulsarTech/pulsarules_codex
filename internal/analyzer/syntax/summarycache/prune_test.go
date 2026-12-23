package summarycache

import (
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestStore_Prune(t *testing.T) {
	t.Parallel()

	const entryBytes = 100
	testCases := []struct {
		name  string
		limit Limit
		want  []string
	}{
		{"under the ceiling keeps all", 4 * entryBytes, []string{"0", "1", "2", "3"}},
		{"over the ceiling drops the oldest down to three quarters", 399, []string{"2", "3"}},
		{"a ceiling below one entry drops all", 60, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := openTemp(t, testCase.limit)
			keys := map[string]string{}
			for idx := range 4 {
				name := strconv.Itoa(idx)
				keys[name] = mustKey(t, store, subjectAt(name))
				store.Save(keys[name], make([]byte, entryBytes-len(seal(nil))))
				used := time.Now().Add(time.Duration(idx-10) * time.Minute)
				if err := os.Chtimes(store.path(keys[name]), used, used); err != nil {
					t.Fatalf("chtimes: %v", err)
				}
			}
			store.Prune()
			var got []string
			for name, key := range keys {
				if _, err := os.Stat(store.path(key)); err == nil {
					got = append(got, name)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("kept %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestStore_Prune_OnlyAfterSave(t *testing.T) {
	t.Parallel()

	store := openTemp(t, 1)
	path := store.path(mustKey(t, store, subjectAt("a.ts")))
	seedFile(t, path, []byte("older run"))
	store.Prune()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("a run that saved nothing pruned the cache: %v", err)
	}
}

func TestStore_Prune_NilStore(t *testing.T) {
	t.Parallel()

	var store *Store
	store.Prune()
}
