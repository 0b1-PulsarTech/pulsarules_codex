package hook

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/skillgate"
)

const (
	maxSessionIDBytes   = 128
	markerSeparator     = "."
	sessionMarkerPrefix = "skill-session-"
	turnMarkerPrefix    = "skill-turn-"
	windowMarkerPrefix  = "skill-window-"
)

type sessionTracker struct {
	marker.Reminders
	sessionID string
}

func newSessionTracker(sessionID string) *sessionTracker {
	if sessionID == "" {
		sessionID = "nosession"
	}
	if !isPlainToken(sessionID) {
		sessionID = "h-" + fingerprint([]byte(sessionID))
	}
	return &sessionTracker{sessionID: sessionID, Session: sessionID}
}

func fingerprint(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func isPlainToken(sessionID string) bool {
	if len(sessionID) > maxSessionIDBytes {
		return false
	}
	for _, char := range sessionID {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z':
		case char >= '0' && char <= '9', char == '_', char == '-':
		default:
			return false
		}
	}
	return true
}

func (tracker *sessionTracker) SessionID() string { return tracker.sessionID }

func (tracker *sessionTracker) Cleanup() {
	tracker.Compact()
	tracker.removeMarkers(skillgate.StatePrefix, marker.SaidPrefix)
}

func (tracker *sessionTracker) Compact() {
	// The skill gate state outlives a compaction: its skills were loaded in this session.
	tracker.removeMarkers("skill-route-", "skill-hook-", sessionMarkerPrefix, turnMarkerPrefix,
		windowMarkerPrefix, marker.RemindPrefix, marker.CallsPrefix, marker.FollowedPrefix,
		marker.InputPrefix, marker.DeniedPrefix, marker.ToldPrefix)
}

func (tracker *sessionTracker) removeMarkers(prefixes ...string) {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return
	}
	// simplification: runs only on "session-end"; opencode's trigger() can't send it,
	// so markers accumulate for the machine's life. Upgrade path: an opencode equivalent.
	for _, entry := range entries {
		name := entry.Name()
		// A plain token holds no dot, so a short id never matches the tail of a longer one.
		if !strings.HasSuffix(name, markerSeparator+tracker.sessionID) {
			continue
		}
		if slices.ContainsFunc(prefixes, func(prefix string) bool {
			return strings.HasPrefix(name, prefix)
		}) {
			_ = os.Remove(filepath.Join(os.TempDir(), name))
		}
	}
}

func (tracker *sessionTracker) markerPath(prefix string) string {
	return filepath.Join(os.TempDir(), prefix+markerSeparator+tracker.sessionID)
}

func (tracker *sessionTracker) MarkSession(name string) { tracker.mark(sessionMarkerPrefix + name) }

func (tracker *sessionTracker) SessionHas(name string) bool {
	return tracker.has(sessionMarkerPrefix + name)
}

func (tracker *sessionTracker) MarkTurn(name string) { tracker.mark(turnMarkerPrefix + name) }

func (tracker *sessionTracker) TurnHas(name string) bool {
	return tracker.has(turnMarkerPrefix + name)
}

func (tracker *sessionTracker) ResetTurn() { tracker.removeMarkers(turnMarkerPrefix) }

func (tracker *sessionTracker) mark(prefix string) {
	_ = os.WriteFile(tracker.markerPath(prefix), nil, disk.ModeFilePrivate)
}

func (tracker *sessionTracker) has(prefix string) bool {
	_, err := os.Stat(tracker.markerPath(prefix))
	return err == nil
}

func (tracker *sessionTracker) OncePerSession(event string) bool {
	return marker.Once(tracker.markerPath("skill-route-" + event))
}

func (tracker *sessionTracker) OncePerWindow(key string, span time.Duration) bool {
	lock := tracker.markerPath(windowMarkerPrefix + key + "-lock")
	return marker.Claim(tracker.markerPath(windowMarkerPrefix+key), lock, span)
}

func (tracker *sessionTracker) WindowClaimed(key string, span time.Duration) bool {
	return marker.Fresh(tracker.markerPath(windowMarkerPrefix+key), span)
}

func (tracker *sessionTracker) FirstEmission(event, content string) bool {
	slot := tracker.markerPath("skill-hook-" + event)
	hash := fingerprint([]byte(content))
	staged, err := os.CreateTemp(os.TempDir(), "skill-stage-")
	if err != nil {
		return true
	}
	defer func() { _ = os.Remove(staged.Name()) }()
	_, writeErr := staged.WriteString(hash)
	_ = staged.Close()
	if writeErr != nil {
		return true
	}
	// Link fails if the marker exists, so of two racing identical emissions only one wins.
	linkErr := os.Link(staged.Name(), slot)
	if linkErr == nil {
		return true
	}
	//nolint:gosec // marker is a deterministic temp path under our control
	if prev, readErr := os.ReadFile(slot); errors.Is(linkErr, fs.ErrExist) && readErr == nil &&
		string(prev) == hash {
		return false
	}
	_ = os.Rename(staged.Name(), slot)
	return true
}

func (tracker *sessionTracker) OncePerTurn(name string) bool {
	return marker.Once(tracker.markerPath(turnMarkerPrefix + name))
}

func (tracker *sessionTracker) SessionClaimed(key string) bool {
	return tracker.has("skill-route-" + key)
}

func (tracker *sessionTracker) TurnClaimed(key string) bool {
	return tracker.has(turnMarkerPrefix + key)
}

func (tracker *sessionTracker) EmissionSeen(key, content string) bool {
	//nolint:gosec // marker is a deterministic temp path under our control
	prev, err := os.ReadFile(tracker.markerPath("skill-hook-" + key))
	return err == nil && string(prev) == fingerprint([]byte(content))
}
