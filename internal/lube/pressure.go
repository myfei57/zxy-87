package lube

import (
	"fmt"
	"strconv"
)

const minPressure = 30

func (c *Controller) Establish(unit string, pressure int) error {
	if pressure < minPressure {
		return fmt.Errorf("lube pressure %d below minimum %d for unit %s", pressure, minPressure, unit)
	}
	pairs := map[string]string{
		"lube:" + unit + ":state":    "established",
		"lube:" + unit + ":pressure": strconv.Itoa(pressure),
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Established(unit string) bool {
	value, ok := c.st.Get("lube:" + unit + ":state")
	return ok && value == "established"
}

func (c *Controller) Pressure(unit string) int {
	value, ok := c.st.Get("lube:" + unit + ":pressure")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) PreLube(unit string) error {
	if err := c.st.Put("lube:"+unit+":state", "prelube"); err != nil {
		return err
	}
	return nil
}
