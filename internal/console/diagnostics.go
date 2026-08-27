package console

import "net/http"

func (s *Server) diagnostics(w http.ResponseWriter, r *http.Request) {
	unit := r.URL.Query().Get("unit")
	if unit == "" {
		writeError(w, http.StatusBadRequest, "missing unit query parameter")
		return
	}
	writeJSON(w, http.StatusOK, s.supervisor.Diagnostics(unit))
}
