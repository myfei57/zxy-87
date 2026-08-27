package bleed

import (
	"fmt"
	"strconv"
)

func (c *Controller) Adjust(unit, source string, position int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.positions[unit] = position
	if err := c.st.Put("bleed:"+unit+":position", strconv.Itoa(position)); err != nil {
		return err
	}
	return nil
}

func (c *Controller) SetValve(unit string, position int) error {
	if position < 0 || position > 100 {
		return fmt.Errorf("bleed valve position %d out of range for unit %s", position, unit)
	}
	return c.Adjust(unit, "operator", position)
}

func (c *Controller) Position(unit string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.positions[unit]
}

func (c *Controller) Open(unit string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.positions[unit] = 100
	pairs := map[string]string{
		"bleed:" + unit + ":valve":    "open",
		"bleed:" + unit + ":position": "100",
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

func (c *Controller) ValveState(unit string) string {
	value, _ := c.st.Get("bleed:" + unit + ":valve")
	return value
}
