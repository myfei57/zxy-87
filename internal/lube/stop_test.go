package lube

import (
	"testing"

	"gasturbine/internal/gen"
	"gasturbine/internal/store"
)

func newController(t *testing.T) (*Controller, *gen.Controller) {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	gens := gen.NewController(st)
	c := NewController(st, gens)
	return c, gens
}

// While the rotor is still turning, stopping lube must be refused so the
// bearing cannot run dry at low speed and overheat.
func TestStopRefusedWhileRotorTurning(t *testing.T) {
	c, gens := newController(t)
	if err := gens.SetSpeed("U1", 200); err != nil {
		t.Fatalf("set speed: %v", err)
	}
	if err := c.Stop("U1"); err == nil {
		t.Fatal("lube stop accepted while rotor still turning")
	}
	if c.Stopped("U1") {
		t.Fatal("lube marked stopped while rotor still turning")
	}
}

// Once the rotor has coasted to a full stop, lube may be shut off.
func TestStopAllowedAfterRotorAtRest(t *testing.T) {
	c, gens := newController(t)
	if err := gens.SetSpeed("U1", 0); err != nil {
		t.Fatalf("set speed: %v", err)
	}
	if err := c.Stop("U1"); err != nil {
		t.Fatalf("lube stop refused at rest: %v", err)
	}
	if !c.Stopped("U1") {
		t.Fatal("lube not marked stopped after rotor at rest")
	}
}
