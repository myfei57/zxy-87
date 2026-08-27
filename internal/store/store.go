package store

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
)

type Store struct {
	mu       sync.RWMutex
	dir      string
	data     map[string]string
	revision int
}

func New(dir string) (*Store, error) {
	s := &Store{dir: dir, data: map[string]string{}}
	if dir == "" {
		return s, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(statePath(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data[normalizeKey(key)]
	return value, ok
}

func (s *Store) Put(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[normalizeKey(key)] = value
	s.revision++
	return s.flush()
}

func (s *Store) PutMany(pairs map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, value := range pairs {
		s.data[normalizeKey(key)] = value
	}
	s.revision++
	return s.flush()
}

func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalized := normalizeKey(key)
	if _, ok := s.data[normalized]; !ok {
		return nil
	}
	delete(s.data, normalized)
	s.revision++
	return s.flush()
}

func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (s *Store) Revision() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revision
}

func (s *Store) flush() error {
	if s.dir == "" {
		return nil
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	target := statePath(s.dir)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}
