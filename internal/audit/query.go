package audit

import "gasturbine/internal/store"

func (r *Recorder) Records() []store.Record {
	return r.st.AuditLog()
}

func (r *Recorder) ByUnit(unit string) []store.Record {
	out := make([]store.Record, 0)
	for _, rec := range r.st.AuditLog() {
		if rec.Unit == unit {
			out = append(out, rec)
		}
	}
	return out
}

func (r *Recorder) ByKind(kind string) []store.Record {
	out := make([]store.Record, 0)
	for _, rec := range r.st.AuditLog() {
		if rec.Kind == kind {
			out = append(out, rec)
		}
	}
	return out
}

func (r *Recorder) Latest(kind string) (store.Record, bool) {
	records := r.ByKind(kind)
	if len(records) == 0 {
		return store.Record{}, false
	}
	return records[len(records)-1], true
}

func (r *Recorder) CountByUnit(unit string) int {
	count := 0
	for _, rec := range r.st.AuditLog() {
		if rec.Unit == unit {
			count++
		}
	}
	return count
}

func (r *Recorder) ByUnitAndKind(unit, kind string) []store.Record {
	out := make([]store.Record, 0)
	for _, rec := range r.st.AuditLog() {
		if rec.Unit == unit && rec.Kind == kind {
			out = append(out, rec)
		}
	}
	return out
}
