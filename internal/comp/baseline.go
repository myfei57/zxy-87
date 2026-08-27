package comp

func DefaultCurve(unit string) Curve {
	return Curve{
		Unit: unit,
		Points: []CurvePoint{
			{Load: 0, Efficiency: 0.70},
			{Load: 50, Efficiency: 0.72},
			{Load: 100, Efficiency: 0.75},
		},
	}
}

func (c *Controller) SetBaseline(unit string, curve Curve) error {
	return c.st.PutJSON("comp:"+unit+":baseline", curve)
}

func SurgeLine(load int) float64 {
	return 0.50 + 0.002*float64(load)
}
