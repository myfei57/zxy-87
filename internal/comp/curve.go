package comp

import (
	"encoding/json"
	"fmt"
)

type CurvePoint struct {
	Load       int     `json:"load"`
	Efficiency float64 `json:"efficiency"`
}

type Curve struct {
	Unit   string       `json:"unit"`
	Points []CurvePoint `json:"points"`
}

func (curve Curve) Efficiency(load int) float64 {
	if len(curve.Points) == 0 {
		return 0
	}
	if load <= curve.Points[0].Load {
		return curve.Points[0].Efficiency
	}
	for i := 1; i < len(curve.Points); i++ {
		prev := curve.Points[i-1]
		next := curve.Points[i]
		if load <= next.Load {
			span := next.Load - prev.Load
			if span <= 0 {
				return next.Efficiency
			}
			ratio := float64(load-prev.Load) / float64(span)
			return prev.Efficiency + ratio*(next.Efficiency-prev.Efficiency)
		}
	}
	last := curve.Points[len(curve.Points)-1]
	return last.Efficiency
}

func (c *Controller) Curve(unit string) Curve {
	var curve Curve
	ok, err := c.st.GetJSON("comp:"+unit+":curve", &curve)
	if err != nil || !ok {
		return DefaultCurve(unit)
	}
	return curve
}

func (c *Controller) Recalibrate(unit string, points []CurvePoint) error {
	if len(points) < 2 {
		return fmt.Errorf("recalibration needs at least two curve points for unit %s", unit)
	}
	curve := Curve{Unit: unit, Points: points}
	raw, err := json.Marshal(curve)
	if err != nil {
		return err
	}
	pairs := map[string]string{
		"comp:" + unit + ":curve":    string(raw),
		"comp:" + unit + ":baseline": string(raw),
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Baseline(unit string) Curve {
	var curve Curve
	ok, err := c.st.GetJSON("comp:"+unit+":baseline", &curve)
	if err != nil || !ok {
		return DefaultCurve(unit)
	}
	return curve
}
