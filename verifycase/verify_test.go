package verifycase

import (
	"math"
	"testing"

	"gasturbine/internal/bleed"
	"gasturbine/internal/comp"
	"gasturbine/internal/store"
)

func TestGtbCompBaselineFresh(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	cp := comp.NewController(st)
	bd := bleed.NewController(st, cp)
	points := []comp.CurvePoint{
		{Load: 0, Efficiency: 0.80},
		{Load: 50, Efficiency: 0.82},
		{Load: 100, Efficiency: 0.85},
	}
	if err := cp.Recalibrate("U1", points); err != nil {
		t.Fatal(err)
	}
	expected := 0.82 - comp.SurgeLine(50)
	margin := bd.Margin("U1", 50)
	if math.Abs(margin-expected) > 1e-9 {
		t.Fatalf("surge margin must follow the recalibrated curve, got %.4f want %.4f", margin, expected)
	}
}
