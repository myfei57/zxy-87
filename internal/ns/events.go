package ns

import "strings"

type Event struct {
	Kind   string
	Unit   string
	Detail string
}

func (s *Supervisor) Notify(kind, unit, detail string) error {
	return s.recorder.Record(kind, unit, detail)
}

func (s *Supervisor) Feed() []Event {
	records := s.recorder.Records()
	out := make([]Event, 0, len(records))
	for _, rec := range records {
		out = append(out, Event{Kind: rec.Kind, Unit: rec.Unit, Detail: rec.Detail})
	}
	return out
}

func splitKey(key string) []string {
	return strings.Split(key, ":")
}
