package store

import "strconv"

func (s *Store) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.data))
	for key, value := range s.data {
		out[key] = value
	}
	return out
}

func (s *Store) Restore(data map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make(map[string]string, len(data))
	for key, value := range data {
		next[normalizeKey(key)] = value
	}
	s.data = next
	s.revision++
	return s.flush()
}

func (s *Store) Has(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.data[normalizeKey(key)]
	return ok
}

func (s *Store) SetIfAbsent(key, value string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalized := normalizeKey(key)
	if _, ok := s.data[normalized]; ok {
		return false, nil
	}
	s.data[normalized] = value
	s.revision++
	if err := s.flush(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) Incr(key string, delta int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := 0
	if raw, ok := s.data[normalizeKey(key)]; ok {
		parsed, err := strconv.Atoi(raw)
		if err == nil {
			current = parsed
		}
	}
	current += delta
	s.data[normalizeKey(key)] = strconv.Itoa(current)
	s.revision++
	if err := s.flush(); err != nil {
		return 0, err
	}
	return current, nil
}

func (s *Store) MultiGet(keys []string) map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.data[normalizeKey(key)]; ok {
			out[key] = value
		}
	}
	return out
}
