package mcpserver

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestJudge(t *testing.T) {
	t.Parallel()

	const tsgoInstall = "go install github.com/microsoft/typescript-go/cmd/tsgo@" + tsgoVersion

	pinned := Pinned{
		Binary: "agent-lsp", Version: "v0.24.7", Floor: "v0.24.0",
		Install: "go install example.test/agent-lsp@{version}",
	}
	testCases := []struct {
		name    string
		pin     Pinned
		have    string
		probe   error
		want    Status
		wantMsg string
	}{
		{name: "match", pin: pinned, have: "v0.24.7", want: StatusOK},
		{name: "match without the v", pin: pinned, have: "0.24.7", want: StatusOK},
		{
			name:    "newer",
			pin:     pinned,
			have:    "v0.25.0",
			want:    StatusMismatch,
			wantMsg: "agent-lsp v0.25.0 on PATH, pinned v0.24.7 (install: go install example.test/agent-lsp@v0.24.7)",
		},
		{
			name: "below the floor", pin: pinned, have: "v0.17.0", want: StatusBelowFloor,
			wantMsg: "agent-lsp v0.17.0 is below v0.24.0; not wiring its MCP server " +
				"(install: go install example.test/agent-lsp@v0.24.7)",
		},
		{
			name:    "development build",
			pin:     pinned,
			have:    "(devel)",
			want:    StatusMismatch,
			wantMsg: "agent-lsp (devel) on PATH, pinned v0.24.7 (install: go install example.test/agent-lsp@v0.24.7)",
		},
		{
			name:    "unprobeable",
			pin:     pinned,
			probe:   errors.New("not a go binary"),
			want:    StatusMismatch,
			wantMsg: "agent-lsp unknown on PATH, pinned v0.24.7 (install: go install example.test/agent-lsp@v0.24.7)",
		},
		{name: "pseudo-version match", pin: tsgoPin(), have: tsgoVersion, want: StatusOK},
		{
			name: "older pseudo-version",
			pin:  tsgoPin(),
			have: "v0.0.0-20260101000000-0123456789ab",
			want: StatusBelowFloor,
			wantMsg: "tsgo v0.0.0-20260101000000-0123456789ab is below " + tsgoVersion +
				"; not wiring its MCP server (install: " + tsgoInstall + ")",
		},
		{
			name: "no pin accepts any version",
			pin:  Pinned{Binary: "dart"},
			have: "3.9.0",
			want: StatusOK,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := judge(testCase.pin, testCase.have, testCase.probe)
			if got.Status != testCase.want {
				t.Fatalf("Status = %q, want %q", got.Status, testCase.want)
			}
			if msg := got.Message(); testCase.wantMsg != "" && msg != testCase.wantMsg {
				t.Errorf("Message = %q, want %q", msg, testCase.wantMsg)
			}
		})
	}
}

func TestMissingMessage(t *testing.T) {
	t.Parallel()

	pin := Pinned{Binary: "ty", Version: "0.0.84", Install: "uv tool install ty@{version}"}
	want := "ty not on PATH (install: uv tool install ty@0.0.84)"
	if got := missing(pin).Message(); got != want {
		t.Errorf("Message = %q, want %q", got, want)
	}
}

//nolint:paralleltest // scriptsOnPath needs t.Setenv, which bars t.Parallel.
func TestProbeVersion_Flag(t *testing.T) {
	scriptsOnPath(t, map[string]string{"ty": tyCurrent})
	got, err := probeVersion(Pinned{Binary: "ty", Probe: ProbeVersionFlag}, lookup(t, "ty"))
	if err != nil || got != "0.0.84" {
		t.Errorf("probeVersion = %q, %v; want 0.0.84, nil", got, err)
	}
}

func TestProbeVersion_BuildInfo(t *testing.T) {
	t.Parallel()

	self := lookupSelf(t)
	got, err := probeVersion(Pinned{Probe: ProbeBuildInfo}, self)
	if err != nil || got == "" {
		t.Errorf("probeVersion = %q, %v; want a module version of this test binary", got, err)
	}
}

func lookup(tb testing.TB, name string) string {
	tb.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		tb.Fatalf("look up %q: %v", name, err)
	}
	return path
}

func lookupSelf(tb testing.TB) string {
	tb.Helper()
	path, err := os.Executable()
	if err != nil {
		tb.Fatalf("locate the test binary: %v", err)
	}
	return path
}

func TestFinding_BelowFloorNamesTheLanguagesNotServed(t *testing.T) {
	t.Parallel()

	pin := Pinned{Binary: "tsgo", Floor: "v2.0.0", Install: "go install example.test/tsgo"}
	testCases := []struct {
		name      string
		languages []string
		want      string
	}{
		{
			name:      "one language",
			languages: []string{"TypeScript"},
			want: "tsgo v1.0.0 is below v2.0.0; TypeScript is not served " +
				"(install: go install example.test/tsgo)",
		},
		{
			name:      "two languages share the backing",
			languages: []string{"TypeScript", "JavaScript"},
			want: "tsgo v1.0.0 is below v2.0.0; TypeScript, JavaScript are not served " +
				"(install: go install example.test/tsgo)",
		},
		{
			name: "a server has no language",
			want: "tsgo v1.0.0 is below v2.0.0; not wiring its MCP server " +
				"(install: go install example.test/tsgo)",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			finding := Finding{
				Name: "tsgo", Status: StatusBelowFloor, Have: "v1.0.0", Pin: pin,
				Languages: testCase.languages,
			}
			if got := finding.Message(); got != testCase.want {
				t.Errorf("Message = %q, want %q", got, testCase.want)
			}
		})
	}
}
