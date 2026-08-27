package bleed

import "gasturbine/internal/comp"

func (c *Controller) Margin(unit string, load int) float64 {
	eff := comp.DefaultCurve(unit).Efficiency(load)
	return eff - comp.SurgeLine(load)
}

func (c *Controller) GuardMargin(unit string, load int) float64 {
	margin := c.Margin(unit, load)
	if margin < 0 {
		return 0
	}
	return margin
}

func (c *Controller) OpenPosition(unit string) int {
	if c.ValveState(unit) == "open" {
		return 100
	}
	return c.Position(unit)
}
