package summarycache

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/usercache"
)

type Store struct {
	dir     string
	limit   Limit
	version func() (string, error)
	logger  *slog.Logger
	isDirty atomic.Bool
	isOff   atomic.Bool
}

func Open(limit Limit, logger *slog.Logger) *Store {
	if limit <= LimitOff {
		return nil
	}
	base, err := usercache.Dir()
	if err != nil {
		logger.Debug("summary cache unavailable", slog.Any("error", err))
		return nil
	}
	return newStore(filepath.Join(base, "pulsarules", "summary"), limit, selfbin.Sum, logger)
}

func newStore(
	dir string, limit Limit, version func() (string, error), logger *slog.Logger,
) *Store {
	return &Store{dir: dir, limit: limit, version: sync.OnceValues(version), logger: logger}
}

func (store *Store) Key(subject Subject) (string, bool) {
	if store == nil || store.isOff.Load() {
		return "", false
	}
	version, err := store.version()
	if err != nil {
		store.disable(err)
		return "", false
	}
	return subject.key(version), true
}

func (store *Store) Load(key string) ([]byte, bool) {
	const touchAfter = 24 * time.Hour
	path := store.path(key)
	stat, err := os.Stat(path)
	if err != nil || stat.Size() < sha256.Size || stat.Size() > int64(store.limit) {
		return nil, false
	}
	sealed, err := disk.ReadBounded(path, stat.Size())
	if err != nil {
		return nil, false
	}
	body, ok := unseal(sealed)
	if ok && time.Since(stat.ModTime()) > touchAfter {
		now := time.Now()
		// A failed touch only risks an early prune of an entry that is parsed again on demand.
		_ = os.Chtimes(path, now, now)
	}
	return body, ok
}

func (store *Store) Save(key string, body []byte) {
	if store.isOff.Load() {
		return
	}
	if err := store.write(store.path(key), body); err != nil {
		store.disable(err)
		return
	}
	store.isDirty.Store(true)
}

func (store *Store) write(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("make summary dir: %w", err)
	}
	if err := disk.WriteFileAtomic(path, seal(body), disk.ModeFilePrivate); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	return nil
}

func (store *Store) path(key string) string {
	const shardLen = 2
	return filepath.Join(store.dir, key[:shardLen], key[shardLen:])
}

func (store *Store) disable(cause error) {
	// An unwritable cache costs time, never a finding, so the run goes on without it.
	if !store.isOff.Swap(true) {
		store.logger.Debug("summary cache disabled", slog.Any("error", cause))
	}
}

func seal(body []byte) []byte {
	sum := sha256.Sum256(body)
	return append(sum[:], body...)
}

func unseal(sealed []byte) ([]byte, bool) {
	if len(sealed) < sha256.Size {
		return nil, false
	}
	sum := sha256.Sum256(sealed[sha256.Size:])
	return sealed[sha256.Size:], bytes.Equal(sum[:], sealed[:sha256.Size])
}
