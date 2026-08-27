package verifycase

import (
	"sync"
	"testing"

	"gasturbine/internal/comb"
	"gasturbine/internal/fuel"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

func TestGtbConcurrentFuelSetpoint(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	seals := seal.NewController(st)
	fuels := fuel.NewController(st, seals)
	cmbs := comb.NewController(st, fuels)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_ = fuels.ApplySetpoint("U1", "governor", 80)
		}()
		go func() {
			defer wg.Done()
			<-start
			_ = cmbs.TempProtect("U1", 640)
		}()
	}
	close(start)
	wg.Wait()
}
