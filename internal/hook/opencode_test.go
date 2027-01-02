package hook

import (
	"fmt"
	"slices"
	"testing"
)

func TestDecodeHookPayloads_OpencodePatch(t *testing.T) {
	t.Parallel()

	const patch = `*** Begin Patch\n*** Add File: c.go\n+c\n*** Update File: a.go\n@@\n-one\n+two\n` +
		`*** Delete File: d.go\n*** End Patch`
	payload := fmt.Appendf(nil,
		`{"cwd":"/work","tool_name":"patch","tool_input":{"patchText":"%s"}}`, patch)

	payloads := decodeHookPayloads(payload, "opencode")
	got := make([]string, 0, len(payloads))
	for _, in := range payloads {
		got = append(got, in.editedPath())
	}
	if want := []string{"/work/c.go", "/work/a.go", ""}; !slices.Equal(got, want) {
		t.Errorf("edited paths = %q, want %q", got, want)
	}
}

func TestDecodeHookPayloads_OpencodeEdit(t *testing.T) {
	t.Parallel()

	got := decodeHookPayloads([]byte(
		`{"cwd":"/work","tool_name":"edit","tool_input":{"path":"a.go","newString":"two"}}`,
	), "opencode")
	if len(got) != 1 || got[0].editedPath() != "/work/a.go" || got[0].patchOp != "" {
		t.Fatalf("payloads = %+v, want the one edit of /work/a.go", got)
	}
}

func TestDispatchStop_OpencodeAsksForNoTrackerUpdate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		dialect string
		want    bool
	}{{dialect: "opencode"}, {dialect: "claude", want: true}}
	for _, testCase := range testCases {
		t.Run(testCase.dialect, func(t *testing.T) {
			t.Parallel()

			rows := (&Dispatcher{dialect: testCase.dialect}).trackerRows()
			idx := slices.IndexFunc(
				rows,
				func(row hookRow) bool { return row.ID == "tracker-stop" },
			)
			if idx < 0 {
				t.Fatal("no tracker-stop row")
			}
			if got := rows[idx].Match(hookPayload{}); got != testCase.want {
				t.Errorf("tracker-stop matches = %v, want %v", got, testCase.want)
			}
		})
	}
}
