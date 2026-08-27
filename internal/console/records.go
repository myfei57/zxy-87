package console

import "net/http"

func (s *Server) audit(w http.ResponseWriter, r *http.Request) {
	unit := r.URL.Query().Get("unit")
	kind := r.URL.Query().Get("kind")
	recorder := s.supervisor.Audit()
	var records any
	switch {
	case unit != "" && kind != "":
		records = recorder.ByUnitAndKind(unit, kind)
	case unit != "":
		records = recorder.ByUnit(unit)
	case kind != "":
		records = recorder.ByKind(kind)
	default:
		records = recorder.Records()
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.supervisor.Feed())
}

func (s *Server) auditLatest(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	record, ok := s.supervisor.Audit().Latest(kind)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"found": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"found": true, "record": record})
}
