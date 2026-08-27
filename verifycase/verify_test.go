package verifycase

import (
	"testing"

	"gasturbine/internal/gen"
	"gasturbine/internal/lube"
	"gasturbine/internal/store"
)

func TestGtbStopOrder(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	gens := gen.NewController(st)
	lubes := lube.NewController(st, gens)
	if err := gens.SetSpeed("U1", 2400); err != nil {
		t.Fatal(err)
	}
	if err := gens.CoastDown("U1"); err != nil {
		t.Fatal(err)
	}
	if err := lubes.Stop("U1"); err == nil {
		t.Fatalf("lube must keep running while the rotor is still fast")
	}
}
