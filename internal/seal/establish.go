package seal

import (
	"fmt"
	"strconv"
)

const minPressure = 20

func (c *Controller) Establish(unit string, pressure int) error {
	if pressure < minPressure {
		return fmt.Errorf("seal gas pressure %d below minimum %d for unit %s", pressure, minPressure, unit)
	}
	pairs := map[string]string{
		"seal:" + unit + ":state":    "established",
		"seal:" + unit + ":pressure": strconv.Itoa(pressure),
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Relieve(unit string) error {
	pairs := map[string]string{
		"seal:" + unit + ":state":    "relieved",
		"seal:" + unit + ":pressure": "0",
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}
