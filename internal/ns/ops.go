package ns

import (
	"fmt"

	"gasturbine/internal/comp"
)

func (s *Supervisor) StartUnit(unit string) error {
	if err := s.lubes.PreLube(unit); err != nil {
		return err
	}
	if err := s.lubes.Establish(unit, 40); err != nil {
		return err
	}
	if err := s.seals.Establish(unit, 30); err != nil {
		return err
	}
	if err := s.comps.Advance(unit, comp.StageStart); err != nil {
		return err
	}
	if err := s.igns.Start(unit); err != nil {
		return err
	}
	if err := s.igns.ReportFlame(unit, true); err != nil {
		return err
	}
	if err := s.igns.VerifyFlame(unit); err != nil {
		return err
	}
	if err := s.comps.Persist(unit, comp.State{Unit: unit, Stage: comp.StageStart, Load: 0, RotorRPM: 3000}); err != nil {
		return err
	}
	if err := s.gens.SetSpeed(unit, 3000); err != nil {
		return err
	}
	if err := s.gens.SyncGrid(unit); err != nil {
		return err
	}
	if err := s.comps.Advance(unit, comp.StageRamp); err != nil {
		return err
	}
	return s.Notify("start", unit, "unit start sequence completed")
}

func (s *Supervisor) StopUnit(unit string) error {
	if err := s.gens.SetLoad(unit, 0); err != nil {
		return err
	}
	if err := s.gens.TripBreaker(unit); err != nil {
		return err
	}
	if err := s.gens.CoastDown(unit); err != nil {
		return err
	}
	if err := s.gens.SetSpeed(unit, 200); err != nil {
		return err
	}
	if err := s.comps.Advance(unit, comp.StageCoast); err != nil {
		return err
	}
	// Rotor must coast down to a full stop before lube is shut off, otherwise
	// the bearing runs dry at low speed and overheats.
	if err := s.gens.SetSpeed(unit, 0); err != nil {
		return err
	}
	if err := s.lubes.Stop(unit); err != nil {
		return err
	}
	if err := s.seals.Relieve(unit); err != nil {
		return err
	}
	return s.Notify("stop", unit, "unit stopped")
}

func (s *Supervisor) Register(unit string) error {
	created, err := s.st.SetIfAbsent("unit:"+unit+":registered", "1")
	if err != nil {
		return err
	}
	if !created {
		return nil
	}
	if err := s.comps.SetBaseline(unit, comp.DefaultCurve(unit)); err != nil {
		return err
	}
	return s.Notify("unit", unit, "unit registered")
}

func (s *Supervisor) RequireRegistered(unit string) error {
	if !s.st.Has("unit:" + unit + ":registered") {
		return fmt.Errorf("unit %s is not registered", unit)
	}
	return nil
}
