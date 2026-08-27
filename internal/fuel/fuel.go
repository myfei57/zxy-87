package fuel

import (
	"sync"

	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

type Controller struct {
	st        *store.Store
	seals     *seal.Controller
	mu        sync.Mutex
	setpoints map[string]int
}

func NewController(st *store.Store, seals *seal.Controller) *Controller {
	return &Controller{st: st, seals: seals, setpoints: map[string]int{}}
}
