package ign

import (
	"gasturbine/internal/fuel"
	"gasturbine/internal/lube"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

type Controller struct {
	st    *store.Store
	lubes *lube.Controller
	fuels *fuel.Controller
	seals *seal.Controller
}

func NewController(st *store.Store, lubes *lube.Controller, fuels *fuel.Controller, seals *seal.Controller) *Controller {
	return &Controller{st: st, lubes: lubes, fuels: fuels, seals: seals}
}
