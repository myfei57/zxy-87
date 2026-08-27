package seal

import "gasturbine/internal/store"

type Controller struct {
	st *store.Store
}

func NewController(st *store.Store) *Controller {
	return &Controller{st: st}
}
