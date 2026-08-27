package ns

import (
	"gasturbine/internal/audit"
	"gasturbine/internal/bleed"
	"gasturbine/internal/comb"
	"gasturbine/internal/comp"
	"gasturbine/internal/fuel"
	"gasturbine/internal/gen"
	"gasturbine/internal/ign"
	"gasturbine/internal/lube"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

type Supervisor struct {
	st       *store.Store
	seals    *seal.Controller
	fuels    *fuel.Controller
	bleeds   *bleed.Controller
	comps    *comp.Controller
	igns     *ign.Controller
	lubes    *lube.Controller
	combs    *comb.Controller
	gens     *gen.Controller
	recorder *audit.Recorder
}

func NewSupervisor(st *store.Store) *Supervisor {
	seals := seal.NewController(st)
	gens := gen.NewController(st)
	lubes := lube.NewController(st, gens)
	comps := comp.NewController(st)
	fuels := fuel.NewController(st, seals)
	combs := comb.NewController(st, fuels)
	igns := ign.NewController(st, lubes, fuels, seals)
	bleeds := bleed.NewController(st, comps)
	recorder := audit.NewRecorder(st)
	return &Supervisor{
		st:       st,
		seals:    seals,
		fuels:    fuels,
		bleeds:   bleeds,
		comps:    comps,
		igns:     igns,
		lubes:    lubes,
		combs:    combs,
		gens:     gens,
		recorder: recorder,
	}
}

func (s *Supervisor) Store() *store.Store {
	return s.st
}

func (s *Supervisor) Seal() *seal.Controller {
	return s.seals
}

func (s *Supervisor) Fuel() *fuel.Controller {
	return s.fuels
}

func (s *Supervisor) Bleed() *bleed.Controller {
	return s.bleeds
}

func (s *Supervisor) Comp() *comp.Controller {
	return s.comps
}

func (s *Supervisor) Ign() *ign.Controller {
	return s.igns
}

func (s *Supervisor) Lube() *lube.Controller {
	return s.lubes
}

func (s *Supervisor) Comb() *comb.Controller {
	return s.combs
}

func (s *Supervisor) Gen() *gen.Controller {
	return s.gens
}

func (s *Supervisor) Audit() *audit.Recorder {
	return s.recorder
}
