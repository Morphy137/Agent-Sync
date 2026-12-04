package service

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sync"

	"agentsync/internal/config"
	"agentsync/internal/filelock"
)

const (
	repoLockPrefix = "repo-"
	repoLockSuffix = ".lock"
	// repoLockHashBytes is how many bytes of the path hash identify a repository lock file.
	repoLockHashBytes = 8
)

// repoLocks holds one mutex per repository.
var repoLocks sync.Map

// lockRepo serializes the operations that fetch or rewrite one repository, across goroutines and, in
// shared mode, across processes. It is held during network reads while the service lock is free.
//
// Lock order: the repository lock is always taken before the service lock, never while holding it.
func (s *Service) lockRepo(root string) (unlock func()) {
	key := filepath.Clean(root)
	value, _ := repoLocks.LoadOrStore(key, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	if !s.mu.shared {
		return mu.Unlock
	}

	hash := sha256.Sum256([]byte(key))
	name := repoLockPrefix + hex.EncodeToString(hash[:repoLockHashBytes]) + repoLockSuffix
	file := filelock.New(filepath.Join(config.GetConfigDir(), name))
	// Like serviceLock, fall back to the in-process lock when the config dir is unusable.
	_ = file.Lock()
	return func() {
		_ = file.Unlock()
		mu.Unlock()
	}
}

// rootPath returns the configured repository root.
func (s *Service) rootPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg.RootPath
}

// lockRootRepo takes the lock of the configured repository and then the service lock.
func (s *Service) lockRootRepo() (unlock func()) {
	for {
		root := s.rootPath()
		unlockRepo := s.lockRepo(root)
		s.mu.Lock()
		if s.cfg.RootPath == root {
			return func() {
				s.mu.Unlock()
				unlockRepo()
			}
		}
		// The root changed while waiting for its lock.
		s.mu.Unlock()
		unlockRepo()
	}
}
