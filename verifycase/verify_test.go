package verifycase

import (
	"testing"

	"gasturbine/internal/comb"
	"gasturbine/internal/fuel"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

func TestGtbExhaustLatchHoldRelease(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	seals := seal.NewController(st)
	fuels := fuel.NewController(st, seals)
	cmbs := comb.NewController(st, fuels)
	if err := fuels.Latch("U1", "trip"); err != nil {
		t.Fatal(err)
	}
	if err := cmbs.ClearAlarm("U1"); err != nil {
		t.Fatal(err)
	}
	if err := cmbs.Reload("U1"); err != nil {
		t.Fatal(err)
	}
	if fuels.Latched("U1") {
		t.Fatalf("fuel latch must release when the exhaust alarm clears and reload is requested")
	}
}
