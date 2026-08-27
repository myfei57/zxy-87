package store

func (s *Store) Transact(apply func(tx map[string]string) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	working := make(map[string]string, len(s.data))
	for key, value := range s.data {
		working[key] = value
	}
	if err := apply(working); err != nil {
		return err
	}
	s.data = working
	s.revision++
	return s.flush()
}
