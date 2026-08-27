package fuel

import (
	"fmt"
	"strconv"
)

func (c *Controller) Open(unit string) error {
	if !c.seals.Established(unit) {
		return fmt.Errorf("fuel valve refused: seal gas not established for unit %s", unit)
	}
	if err := c.st.Put("fuel:"+unit+":valve", "open"); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Close(unit string) error {
	if err := c.st.Put("fuel:"+unit+":valve", "closed"); err != nil {
		return err
	}
	return nil
}

func (c *Controller) ValveOpen(unit string) bool {
	value, ok := c.st.Get("fuel:" + unit + ":valve")
	return ok && value == "open"
}

func (c *Controller) SetValvePosition(unit string, position int) error {
	if position < 0 || position > 100 {
		return fmt.Errorf("fuel valve position %d out of range for unit %s", position, unit)
	}
	if err := c.st.Put("fuel:"+unit+":valvepos", strconv.Itoa(position)); err != nil {
		return err
	}
	return nil
}

func (c *Controller) ValvePosition(unit string) int {
	value, ok := c.st.Get("fuel:" + unit + ":valvepos")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) FlowAt(unit string) int {
	if !c.ValveOpen(unit) {
		return 0
	}
	setpoint := c.CurrentSetpoint(unit)
	position := c.ValvePosition(unit)
	if position == 0 {
		position = 50
	}
	return setpoint * position / 100
}
