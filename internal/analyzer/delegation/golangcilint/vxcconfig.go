package golangcilint

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

const copyPrefix = ".pulsarules-vxc-"

var (
	errConfigShape  = errors.New("unexpected linter config shape")
	errConfigDecode = errors.New("decode linter config")
	errConfigTOML   = errors.New("vxc reads a yaml or json linter config, not toml")
)

func forcedVXCConfig(configPath string) (runConfig, error) {
	var root yaml.Node
	dir := ""
	if filepath.Ext(configPath) == ".toml" {
		return runConfig{}, errConfigTOML
	}
	if configPath != "" {
		//nolint:gosec // configPath comes from the project's configured linter file.
		content, err := os.ReadFile(configPath)
		if err != nil {
			return runConfig{}, fmt.Errorf("read linter config: %w", err)
		}
		if err = safeyaml.Unmarshal(content, &root); err != nil {
			return runConfig{}, fmt.Errorf("%w: %w", errConfigDecode, err)
		}
		dir = filepath.Dir(configPath)
	}
	if err := ensureEnabledLinters(&root); err != nil {
		return runConfig{}, err
	}
	sweepDeadCopies(dir)
	// Beside the original, so paths the config resolves against its own dir keep resolving.
	file, err := os.CreateTemp(dir, copyPattern())
	if err != nil {
		return runConfig{}, fmt.Errorf("create temporary linter config: %w", err)
	}
	remove := removeOnSignal(func() { _ = os.Remove(file.Name()) })
	if err = yaml.NewEncoder(file).Encode(&root); err != nil {
		_ = file.Close()
		remove()
		return runConfig{}, fmt.Errorf("write temporary linter config: %w", err)
	}
	if err = file.Close(); err != nil {
		remove()
		return runConfig{}, fmt.Errorf("close temporary linter config: %w", err)
	}
	return runConfig{
		path:      filepath.Clean(file.Name()),
		remove:    remove,
		unhonored: unhonoredSections(&root),
	}, nil
}

func unhonoredSections(root *yaml.Node) []string {
	var section severitySection
	if safeyaml.DecodeNode(root, &section) != nil || !section.raises() {
		return nil
	}
	return []string{"severity"}
}

func removeOnSignal(remove func()) func() {
	signals := make(chan os.Signal, 1)
	// A signal the process was started ignoring stays ignored: catching it would end nothing.
	for _, watched := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		if !signal.Ignored(watched) {
			signal.Notify(signals, watched)
		}
	}
	release := watchCopy(signals, remove, func(received os.Signal) {
		signal.Stop(signals)
		// Default handling is back, so the same signal now ends the process as it would have.
		if self, err := os.FindProcess(os.Getpid()); err == nil {
			_ = self.Signal(received)
		}
	})
	return func() {
		signal.Stop(signals)
		release()
	}
}

func watchCopy(signals <-chan os.Signal, remove func(), raise func(os.Signal)) func() {
	done := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		select {
		case received := <-signals:
			remove()
			raise(received)
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-exited
		remove()
	}
}

func copyPattern() string {
	// The owner's pid in the name lets a later run tell a dead run's leftover from a live copy.
	return fmt.Sprintf("%s%d-*.yml", copyPrefix, os.Getpid())
}

func sweepDeadCopies(dir string) {
	copies, err := filepath.Glob(filepath.Join(cmp.Or(dir, os.TempDir()), copyPrefix+"*-*.yml"))
	if err != nil {
		return
	}
	for _, path := range copies {
		owner, _, _ := strings.Cut(strings.TrimPrefix(filepath.Base(path), copyPrefix), "-")
		pid, parseErr := strconv.Atoi(owner)
		if parseErr == nil && !isAlive(pid) {
			_ = os.Remove(path)
		}
	}
}

func isAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Where a probe signal is unsupported the error is neither of these, and the copy stays.
	err = proc.Signal(syscall.Signal(0))
	return !errors.Is(err, os.ErrProcessDone) && !errors.Is(err, syscall.ESRCH)
}
