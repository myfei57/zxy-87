package store

import (
	"bufio"
	"encoding/json"
	"os"
	"sort"
)

type Record struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Unit   string `json:"unit"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}

func (s *Store) AppendAudit(rec Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if s.dir == "" {
		s.data["audit:"+rec.ID] = string(raw)
		s.revision++
		return nil
	}
	file, err := os.OpenFile(auditPath(s.dir), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(append(raw, '\n'))
	return err
}

func (s *Store) AuditLog() []Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	records := make([]Record, 0)
	if s.dir != "" {
		file, err := os.Open(auditPath(s.dir))
		if err != nil {
			return records
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var rec Record
			if json.Unmarshal(scanner.Bytes(), &rec) == nil {
				records = append(records, rec)
			}
		}
		sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
		return records
	}
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		if len(key) > 6 && key[:6] == "audit:" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		var rec Record
		if json.Unmarshal([]byte(s.data[key]), &rec) == nil {
			records = append(records, rec)
		}
	}
	return records
}
