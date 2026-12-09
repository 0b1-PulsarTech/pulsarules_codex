package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type actionStep struct {
	Name string `yaml:"name"`
	If   string `yaml:"if"`
	Run  string `yaml:"run"`
}

type actionFile struct {
	Inputs map[string]struct {
		Default string `yaml:"default"`
	} `yaml:"inputs"`
	Runs struct {
		Steps []actionStep `yaml:"steps"`
	} `yaml:"runs"`
}

func readAction(t *testing.T) actionFile {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "action.yml"))
	if err != nil {
		t.Fatalf("read action: %v", err)
	}
	var action actionFile
	if err = yaml.Unmarshal(content, &action); err != nil {
		t.Fatalf("parse action: %v", err)
	}
	return action
}

func TestAction_TrustsProjectCommandsOnlyWhenAsked(t *testing.T) {
	t.Parallel()

	action := readAction(t)
	input, isDeclared := action.Inputs["trust-project-commands"]
	if !isDeclared || input.Default != "false" {
		t.Fatalf("input trust-project-commands = %+v (declared %v), want default false",
			input, isDeclared)
	}
	steps := action.Runs.Steps
	trustAt := slices.IndexFunc(steps, func(step actionStep) bool {
		return strings.Contains(step.Run, "pulsarules_cli trust ") &&
			strings.Contains(step.Run, "--apply")
	})
	gateAt := slices.IndexFunc(steps, func(step actionStep) bool {
		return strings.Contains(step.Run, "args=(governance ")
	})
	if trustAt < 0 || gateAt < 0 || trustAt > gateAt {
		t.Fatalf("trust step at %d, governance at %d; want trust --apply before governance",
			trustAt, gateAt)
	}
	want := "inputs.trust-project-commands == 'true'"
	if !strings.Contains(steps[trustAt].If, want) {
		t.Fatalf("trust step if = %q, want it gated on %q", steps[trustAt].If, want)
	}
}
