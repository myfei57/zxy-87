package bleed

import (
	"sync"

	"gasturbine/internal/comp"
	"gasturbine/internal/store"
)

type Controller struct {
	st        *store.Store
	comp      *comp.Controller
	mu        sync.Mutex
	positions map[string]int
}

func NewController(st *store.Store, compController *comp.Controller) *Controller {
	return &Controller{st: st, comp: compController, positions: map[string]int{}}
}
