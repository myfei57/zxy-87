package verifycase

import (
	"testing"

	"gasturbine/internal/comb"
	"gasturbine/internal/fuel"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

func TestGtbExhaustLatchReset(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	seals := seal.NewController(st)
	fuels := fuel.NewController(st, seals)
	cmbs := comb.NewController(st, fuels)
	if err := cmbs.AlarmLatch("U1", "exhaust overtemp"); err != nil {
		t.Fatal(err)
	}
	if err := cmbs.ClearAlarm("U1"); err != nil {
		t.Fatal(err)
	}
	if low := fuels.LowLimit("U1"); low != 100 {
		t.Fatalf("fuel low limit must recover to 100 after the exhaust alarm clears, got %d", low)
	}
}
