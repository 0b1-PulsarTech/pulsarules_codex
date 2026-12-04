package mcpserver

import (
	"context"
	"debug/buildinfo"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

type Probe string

const (
	ProbeNone        Probe = ""
	ProbeBuildInfo   Probe = "buildinfo"
	ProbeVersionFlag Probe = "version-flag"
	// ProbeVersionsFile reads the pin's Key from the svelte-tools VERSIONS file, never a container.
	ProbeVersionsFile Probe = "versions-file"
)

type Status string

const (
	StatusOK         Status = "ok"
	StatusMissing    Status = "missing"
	StatusMismatch   Status = "mismatch"
	StatusBelowFloor Status = "below-floor"
)

type Pinned struct {
	Binary  string
	Version string
	Floor   string
	Install string
	Probe   Probe
	Key     string
}

type Finding struct {
	Name    string
	Status  Status
	Have    string
	Pin     Pinned
	Version string
	// Languages names the languages left unserved when the finding is below the floor.
	Languages []string
}

func (pin Pinned) installCommand(version string) string {
	return strings.ReplaceAll(pin.Install, "{version}", version)
}

func (finding Finding) Message() string {
	install := finding.Pin.installCommand(finding.Version)
	if finding.Pin.Probe == ProbeVersionsFile && finding.Status == StatusMismatch {
		return fmt.Sprintf("%s %s in the svelte-tools VERSIONS file, pinned %s (update: %s)",
			finding.Name, finding.Have, finding.Version, install)
	}
	switch finding.Status {
	case StatusMissing:
		return fmt.Sprintf("%s not on PATH (install: %s)", finding.Name, install)
	case StatusBelowFloor:
		return fmt.Sprintf("%s %s is below %s; %s (install: %s)",
			finding.Name, finding.Have, finding.Pin.Floor, finding.consequence(), install)
	}
	return fmt.Sprintf("%s %s on PATH, pinned %s (install: %s)",
		finding.Name, finding.Have, finding.Version, install)
}

func (finding Finding) consequence() string {
	switch len(finding.Languages) {
	case 0:
		return "not wiring its MCP server"
	case 1:
		return finding.Languages[0] + " is not served"
	}
	return strings.Join(finding.Languages, ", ") + " are not served"
}

func missing(pin Pinned) Finding {
	return Finding{Name: pin.Binary, Status: StatusMissing, Pin: pin, Version: pin.Version}
}

func semverOf(version string) string { return "v" + strings.TrimPrefix(version, "v") }

func judge(pin Pinned, have string, probeErr error) Finding {
	finding := Finding{
		Name:    pin.Binary,
		Status:  StatusOK,
		Have:    have,
		Pin:     pin,
		Version: pin.Version,
	}
	if pin.Version == "" {
		return finding
	}
	if probeErr != nil {
		finding.Have = "unknown"
	}
	if probeErr == nil && semverOf(have) == semverOf(pin.Version) {
		return finding
	}
	finding.Status = StatusMismatch
	valid := probeErr == nil && semver.IsValid(semverOf(have))
	if valid && pin.Floor != "" && semver.Compare(semverOf(have), semverOf(pin.Floor)) < 0 {
		finding.Status = StatusBelowFloor
	}
	return finding
}

func probeVersion(pin Pinned, path string) (string, error) {
	switch pin.Probe {
	case ProbeBuildInfo:
		build, err := buildinfo.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read build info of %q: %w", path, err)
		}
		return build.Main.Version, nil
	case ProbeVersionsFile:
		return versionOf(pin.Key), nil
	case ProbeVersionFlag:
		const (
			probeTimeout = 5 * time.Second
			versionField = 1
		)
		ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
		defer cancel()
		//nolint:gosec // G204: path comes from exec.LookPath of a catalogue binary name.
		out, err := exec.CommandContext(ctx, path, "--version").Output()
		if err != nil {
			return "", fmt.Errorf("run %q --version: %w", path, err)
		}
		fields := strings.Fields(string(out))
		if len(fields) <= versionField {
			return "", fmt.Errorf("run %q --version: unexpected output %q", path, out)
		}
		return fields[versionField], nil
	}
	return "", nil
}

func check(pin Pinned, path string) Finding {
	if pin.Version == "" {
		return Finding{Name: pin.Binary, Status: StatusOK, Pin: pin}
	}
	have, err := probeVersion(pin, path)
	// An absent VERSIONS file or key says nothing about drift.
	if pin.Probe == ProbeVersionsFile && have == "" {
		return Finding{Name: pin.Binary, Status: StatusOK, Pin: pin}
	}
	return judge(pin, have, err)
}
