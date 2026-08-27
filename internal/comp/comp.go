package comp

import (
	"strconv"

	"gasturbine/internal/store"
)

type Controller struct {
	st *store.Store
}

func NewController(st *store.Store) *Controller {
	return &Controller{st: st}
}

func atoi(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}
