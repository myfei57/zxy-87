package console

import (
	"net/http"
	"path/filepath"
)

func (s *Server) redirectRoot(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/web/overview.html", http.StatusFound)
}

func (s *Server) webFiles() http.Handler {
	root := filepath.Join(s.webRoot, "web")
	return http.StripPrefix("/web/", http.FileServer(http.Dir(root)))
}
