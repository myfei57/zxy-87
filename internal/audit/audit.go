package audit

import (
	"time"

	"gasturbine/internal/store"

	"github.com/google/uuid"
)

type Recorder struct {
	st *store.Store
}

func NewRecorder(st *store.Store) *Recorder {
	return &Recorder{st: st}
}

func (r *Recorder) Record(kind, unit, detail string) error {
	rec := store.Record{
		ID:     uuid.NewString(),
		Kind:   kind,
		Unit:   unit,
		Detail: detail,
		At:     time.Now().UTC().Format(time.RFC3339),
	}
	return r.st.AppendAudit(rec)
}
