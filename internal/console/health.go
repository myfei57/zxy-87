package console

import "net/http"

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"revision": s.st.Revision(),
		"audit":    s.supervisor.Audit().Total(),
		"units":    len(s.supervisor.Units()),
	})
}
