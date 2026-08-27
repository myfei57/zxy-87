package console

import (
	"net/http"

	"gasturbine/internal/ns"
	"gasturbine/internal/store"
)

type Server struct {
	st         *store.Store
	supervisor *ns.Supervisor
	webRoot    string
	router     http.Handler
}

func New(st *store.Store, webRoot string) (*Server, error) {
	supervisor := ns.NewSupervisor(st)
	server := &Server{st: st, supervisor: supervisor, webRoot: webRoot}
	server.router = server.routes()
	return server, nil
}

func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) Supervisor() *ns.Supervisor {
	return s.supervisor
}
