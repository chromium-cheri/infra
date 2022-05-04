package utilities

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"infra/libs/cipkg"

	"github.com/danjacques/gofslock/fslock"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/system/filesystem"
)

func blocker() error { return clock.Sleep(context.Background(), time.Millisecond*10).Err }

type LocalStorage struct {
	storagePath string
	packages    map[string]cipkg.Package
}

func NewLocalStorage(path string) (cipkg.Storage, error) {
	if err := os.MkdirAll(path, os.ModePerm); err != nil {
		return nil, fmt.Errorf("initialize local storage failed: %s: %w", path, err)
	}
	s := &LocalStorage{
		storagePath: path,
		packages:    make(map[string]cipkg.Package),
	}
	// TODO: load drvs
	return s, nil
}

func (s *LocalStorage) Get(id string) cipkg.Package {
	return s.packages[id]
}

func (s *LocalStorage) Add(drv cipkg.Derivation) cipkg.Package {
	id := drv.ID()
	pkg := &LocalStoragePackage{
		baseDirectory: filepath.Join(s.storagePath, id),
		derivation:    drv,
		lockFile:      filepath.Join(s.storagePath, fmt.Sprintf(".%s.lock", id)),
	}
	s.packages[id] = pkg
	return pkg
}

func (s *LocalStorage) Prune(ttl time.Duration) error {
	// TODO
	return nil
}

type LocalStoragePackage struct {
	baseDirectory string
	derivation    cipkg.Derivation
	lockFile      string
	rlockHandle   fslock.Handle
}

func (p *LocalStoragePackage) Derivation() cipkg.Derivation {
	return p.derivation
}

func (p *LocalStoragePackage) Directory() string {
	return filepath.Join(p.baseDirectory, "contents")
}

func (p *LocalStoragePackage) Build(builder func(cipkg.Package) error) error {
	if p.rlockHandle != nil {
		return fmt.Errorf("can't build package when read lock is held")
	}

	return fslock.WithBlocking(p.lockFile, blocker, func() error {
		if p.Available() {
			return nil
		}

		if err := filesystem.RemoveAll(p.baseDirectory); err != nil {
			return fmt.Errorf("remove package dir failed: %s: %w", p.Directory(), err)
		}
		if err := os.MkdirAll(p.Directory(), os.ModePerm); err != nil {
			return fmt.Errorf("create package dir failed: %s: %w", p.Directory(), err)
		}

		if err := builder(p); err != nil {
			return fmt.Errorf("build derivation failed: %s: %w", p.Derivation(), err)
		}

		drvDir := filepath.Join(p.stampPath())
		f, err := os.Create(drvDir)
		if err != nil {
			return fmt.Errorf("create stamp file failed: %s: %w", drvDir, err)
		}
		defer f.Close()
		if err := json.NewEncoder(f).Encode(p.Derivation()); err != nil {
			return fmt.Errorf("encode stamp file failed: %s: %w", drvDir, err)
		}
		return nil
	})
}

func (p *LocalStoragePackage) TryRemove() (ok bool, err error) {
	switch err := fslock.With(p.lockFile, func() error {
		if err := filesystem.RemoveAll(p.baseDirectory); err != nil {
			return fmt.Errorf("remove package dir failed: %s: %w", p.Directory(), err)
		}
		return nil
	}); err {
	case nil:
		return true, nil
	case fslock.ErrLockHeld:
		return false, nil
	default:
		return false, err
	}
}

func (p *LocalStoragePackage) Available() bool {
	if _, err := os.Stat(p.stampPath()); err != nil {
		return false
	}
	return true
}

func (p *LocalStoragePackage) RLock() error {
	if p.rlockHandle != nil {
		return fmt.Errorf("acquire read lock multiple times on same package")
	}
	h, err := fslock.LockSharedBlocking(p.lockFile, blocker)
	if err != nil {
		return fmt.Errorf("failed to acquire read lock: %w", err)
	}
	if err := func() error {
		if err := h.PreserveExec(); err != nil {
			return fmt.Errorf("failed to perserve lock: %w", err)
		}
		if !p.Available() {
			h.Unlock()
			return fmt.Errorf("package not available")
		}
		return nil
	}(); err != nil {
		h.Unlock()
		return err
	}
	p.rlockHandle = h
	return nil
}

func (p *LocalStoragePackage) RUnlock() error {
	if err := p.rlockHandle.Unlock(); err != nil {
		return fmt.Errorf("failed to release read lock: %w", err)
	}
	p.rlockHandle = nil
	return nil
}

func (p *LocalStoragePackage) stampPath() string {
	return filepath.Join(p.baseDirectory, "derivation.json")
}
