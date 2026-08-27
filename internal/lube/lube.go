package lube

import (
	"gasturbine/internal/gen"
	"gasturbine/internal/store"
)

type Controller struct {
	st   *store.Store
	gens *gen.Controller
}

func NewController(st *store.Store, gens *gen.Controller) *Controller {
	return &Controller{st: st, gens: gens}
}
