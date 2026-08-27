package verifycase

import (
	"testing"

	"gasturbine/internal/gen"
	"gasturbine/internal/ign"
	"gasturbine/internal/lube"
	"gasturbine/internal/store"
)

func TestGtbLubeBeforeStart(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	gens := gen.NewController(st)
	lubes := lube.NewController(st, gens)
	igs := ign.NewController(st, lubes, nil, nil)
	if err := igs.Crank("U1"); err == nil {
		t.Fatalf("cranking must wait for the lube pressure to be established")
	}
}
