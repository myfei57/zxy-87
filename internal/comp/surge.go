package comp

func (c *Controller) SurgeDemand(unit string, load int, current int) int {
	demand := c.surgeTarget(unit, load)
	if demand > current {
		return demand
	}
	return current
}

func (c *Controller) surgeTarget(unit string, load int) int {
	margin := c.SurgeMargin(unit, load)
	if margin < 0.05 {
		return 100
	}
	if margin < 0.12 {
		return 60
	}
	return 0
}

func (c *Controller) SurgeMargin(unit string, load int) float64 {
	eff := c.Baseline(unit).Efficiency(load)
	return eff - SurgeLine(load)
}

func (c *Controller) RecordSurge(unit string) error {
	_, err := c.st.Incr("comp:"+unit+":surgecount", 1)
	return err
}

func (c *Controller) SurgeCount(unit string) int {
	value, ok := c.st.Get("comp:" + unit + ":surgecount")
	if !ok {
		return 0
	}
	return atoi(value)
}
