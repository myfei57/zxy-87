package fuel

import "strconv"

func (c *Controller) ApplySetpoint(unit, source string, value int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if source == "protection" || value < c.setpoints[unit] || c.setpoints[unit] == 0 {
		c.setpoints[unit] = value
	}
	if err := c.st.Put("fuel:"+unit+":setpoint", strconv.Itoa(c.setpoints[unit])); err != nil {
		return err
	}
	return nil
}

func (c *Controller) CurrentSetpoint(unit string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.setpoints[unit]
}
