package verifycase

import (
	"sync"
	"testing"

	"gasturbine/internal/bleed"
	"gasturbine/internal/comp"
	"gasturbine/internal/store"
)

func TestGtbConcurrentBleedAdjust(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	cp := comp.NewController(st)
	bd := bleed.NewController(st, cp)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			demand := cp.SurgeDemand("U1", 60, bd.Position("U1"))
			_ = bd.Adjust("U1", "surge", demand)
		}()
		go func() {
			defer wg.Done()
			<-start
			_ = bd.Adjust("U1", "governor", 20)
		}()
	}
	close(start)
	wg.Wait()
}
