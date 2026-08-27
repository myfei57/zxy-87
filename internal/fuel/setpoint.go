package fuel

import "strconv"

func (c *Controller) ApplySetpoint(unit, source string, value int) error {
	c.setpoints[unit] = value
	if err := c.st.Put("fuel:"+unit+":setpoint", strconv.Itoa(value)); err != nil {
		return err
	}
	return nil
}

func (c *Controller) CurrentSetpoint(unit string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.setpoints[unit]
}
