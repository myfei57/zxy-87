package seal

import "strconv"

type Status struct {
	Unit        string
	Established bool
	Pressure    int
}

func (c *Controller) Established(unit string) bool {
	value, ok := c.st.Get("seal:" + unit + ":state")
	return ok && value == "established"
}

func (c *Controller) Pressure(unit string) int {
	value, ok := c.st.Get("seal:" + unit + ":pressure")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) Status(unit string) Status {
	return Status{Unit: unit, Established: c.Established(unit), Pressure: c.Pressure(unit)}
}

func (c *Controller) Ready(unit string) bool {
	return c.Established(unit) && c.Pressure(unit) >= minPressure
}

func (c *Controller) SealDiff(unit string) int {
	diff := c.Pressure(unit) - minPressure
	if diff < 0 {
		return 0
	}
	return diff
}
