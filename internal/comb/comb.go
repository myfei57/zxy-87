package comb

import (
	"gasturbine/internal/fuel"
	"gasturbine/internal/store"
)

type Controller struct {
	st    *store.Store
	fuels *fuel.Controller
}

func NewController(st *store.Store, fuels *fuel.Controller) *Controller {
	return &Controller{st: st, fuels: fuels}
}
