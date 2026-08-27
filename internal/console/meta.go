package console

import "net/http"

func (s *Server) meta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"project": "gasturbine",
		"units":   s.supervisor.Units(),
		"modules": []string{
			"fuel", "seal", "bleed", "comp", "ign", "lube",
			"comb", "gen", "store", "audit", "ns", "console",
		},
	})
}
