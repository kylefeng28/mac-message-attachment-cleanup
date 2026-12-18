// Package keep persists attachment paths selected for retention.
package keep

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"unicode/utf8"
)

// Store is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	file  string
	paths map[string]bool
}

// Open loads the user's keep list. A missing file starts an empty list.
func Open() (*Store, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "mac-message-attachments-cleanup")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return load(filepath.Join(dir, "keep.json"))
}
func load(file string) (*Store, error) {
	s := &Store{file: file, paths: make(map[string]bool)}
	data, err := os.ReadFile(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, err
	}
	if paths == nil {
		return nil, errors.New("keep.json: expected a path list")
	}
	for _, p := range paths {
		s.paths[p] = true
	}
	return s, nil
}

// Contains reports whether the exact path is kept.
func (s *Store) Contains(path string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.paths[path]
}

// Add atomically persists path. Repeated additions are a no-op.
func (s *Store) Add(path string) error { return s.set(path, true) }

func (s *Store) Remove(path string) error { return s.set(path, false) }

func (s *Store) set(path string, value bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !utf8.ValidString(path) {
		return errors.New("keep: path is not valid UTF-8")
	}
	return s.withLatest(func() error { return s.save(path, value) })
}

// WithLockedPaths prevents other app sessions changing protection while
// the caller checks and moves a batch. The callback must not reenter Store.
func (s *Store) WithLockedPaths(fn func(func(string) bool) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.withLatest(func() error { return fn(func(path string) bool { return s.paths[path] }) })
}

func (s *Store) withLatest(fn func() error) error {

	lock, err := os.OpenFile(s.file+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	latest, err := load(s.file)
	if err != nil {
		return err
	}
	s.paths = latest.paths
	return fn()
}

func (s *Store) save(path string, value bool) error {
	if s.paths[path] == value {
		return nil
	}
	paths := make([]string, 0, len(s.paths)+1)
	for p := range s.paths {
		if p != path {
			paths = append(paths, p)
		}
	}
	if value {
		paths = append(paths, path)
	}
	slices.Sort(paths)

	f, err := os.CreateTemp(filepath.Dir(s.file), ".keep-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(paths); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), s.file); err != nil {
		return err
	}
	if value {
		s.paths[path] = true
	} else {
		delete(s.paths, path)
	}
	return nil
}
